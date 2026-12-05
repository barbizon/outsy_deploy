package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

type PostgresSignalRepository struct {
	pool *pgxpool.Pool
}

func NewSignalRepository(pool *pgxpool.Pool) *PostgresSignalRepository {
	return &PostgresSignalRepository{pool: pool}
}

func (r *PostgresSignalRepository) Create(ctx context.Context, req model.RaiseSignalRequest) (uuid.UUID, error) {
	var id uuid.UUID

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Deactivate any existing active signals for this person and spot
	_, err = tx.Exec(ctx,
		`UPDATE signals SET active = false WHERE person_id = $1 AND spot_id = $2 AND active = true`,
		req.PersonID, req.SpotID,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("deactivate old signals: %w", err)
	}

	// Expiry set to spot's event_end (or 24h fallback), set by handler
	err = tx.QueryRow(ctx,
		`INSERT INTO signals (person_id, spot_id, location, location_name, message, pulse_type, expires_at)
		 VALUES ($1, $2, ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography, $5, $6, $8, $7)
		 RETURNING id`,
		req.PersonID, req.SpotID, req.Lng, req.Lat, req.LocationName, req.Message, req.ExpiresAt, req.PulseType,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert signal: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, fmt.Errorf("commit transaction: %w", err)
	}

	return id, nil
}

func (r *PostgresSignalRepository) Cancel(ctx context.Context, signalID uuid.UUID, ownerID *uuid.UUID) error {
	query := `UPDATE signals SET active = false WHERE id = $1 AND active = true`
	args := []any{signalID}
	if ownerID != nil {
		query += ` AND person_id = $2`
		args = append(args, *ownerID)
	}
	ct, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("cancel signal: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("signal not found or already cancelled")
	}
	return nil
}

// SetMessage changes the message on a person's own live pulse ("running 10 minutes late").
func (r *PostgresSignalRepository) SetMessage(ctx context.Context, signalID, personID uuid.UUID, message string) error {
	ct, err := r.pool.Exec(ctx, `UPDATE signals SET message = $3 WHERE id = $1 AND person_id = $2 AND active = true`, signalID, personID, message)
	if err != nil {
		return fmt.Errorf("set signal message: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("signal not found")
	}
	return nil
}

func (r *PostgresSignalRepository) FindByPerson(ctx context.Context, personID uuid.UUID) ([]model.SignalPersonItem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT h.id, h.spot_id, t.title, t.name, t.photo_url, t.activity_type,
		        ST_Y(h.location::geometry) AS lat, ST_X(h.location::geometry) AS lng,
		        h.message, h.pulse_type,
		        h.created_at, h.expires_at, t.event_start, t.event_end
		 FROM signals h
		 JOIN spots t ON t.id = h.spot_id
		 WHERE h.person_id = $1
		   AND h.active = true
		   AND h.expires_at > NOW()
		 ORDER BY h.created_at DESC`,
		personID,
	)
	if err != nil {
		return nil, fmt.Errorf("query signals by person: %w", err)
	}
	defer rows.Close()

	var signals []model.SignalPersonItem
	for rows.Next() {
		var h model.SignalPersonItem
		if err := rows.Scan(&h.ID, &h.SpotID, &h.SpotTitle, &h.SpotName, &h.SpotPhotoURL, &h.ActivityType, &h.Lat, &h.Lng, &h.Message, &h.PulseType, &h.CreatedAt, &h.ExpiresAt, &h.EventStart, &h.EventEnd); err != nil {
			return nil, fmt.Errorf("scan signal: %w", err)
		}
		signals = append(signals, h)
	}
	return signals, rows.Err()
}

func (r *PostgresSignalRepository) FindBySpot(ctx context.Context, spotID uuid.UUID) ([]model.SignalListItem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT h.id, h.person_id, c.name, CASE WHEN c.hide_phone THEN '' ELSE c.phone END, c.photo_url,
		        ST_Y(h.location::geometry) AS lat, ST_X(h.location::geometry) AS lng,
		        h.message, h.pulse_type,
		        h.created_at, h.expires_at
		 FROM signals h
		 JOIN persons c ON c.id = h.person_id
		 WHERE h.spot_id = $1
		   AND h.active = true
		   AND h.expires_at > NOW()
		 ORDER BY h.created_at DESC`,
		spotID,
	)
	if err != nil {
		return nil, fmt.Errorf("query signals by spot: %w", err)
	}
	defer rows.Close()

	var signals []model.SignalListItem
	for rows.Next() {
		var h model.SignalListItem
		if err := rows.Scan(&h.ID, &h.PersonID, &h.PersonName, &h.PersonPhone, &h.PersonPhotoURL, &h.Lat, &h.Lng, &h.Message, &h.PulseType, &h.CreatedAt, &h.ExpiresAt); err != nil {
			return nil, fmt.Errorf("scan signal: %w", err)
		}
		signals = append(signals, h)
	}
	return signals, rows.Err()
}

// ListLatest is the admin list: pulses, newest first, of one spot, or of the spots in a state
// ("active", "upcoming", "inactive"; "" is all).
func (r *PostgresSignalRepository) ListLatest(ctx context.Context, spotID *uuid.UUID, state string, page, pageSize int) ([]model.SignalAdminItem, int, error) {
	where := `h.active = true AND ($1::uuid IS NULL OR h.spot_id = $1)` + spotStateWhere(state)
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM signals h JOIN spots s ON s.id = h.spot_id WHERE `+where, spotID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count signals: %w", err)
	}
	rows, err := r.pool.Query(ctx,
		`SELECT h.id, h.person_id, c.name, CASE WHEN c.hide_phone THEN '' ELSE c.phone END, c.photo_url,
		        ST_Y(h.location::geometry) AS lat, ST_X(h.location::geometry) AS lng,
		        h.message, h.pulse_type, h.created_at, h.expires_at,
		        s.id, CASE WHEN s.title <> '' THEN s.title ELSE s.name END, COALESCE(rt.score, 0)
		 FROM signals h
		 JOIN persons c ON c.id = h.person_id
		 JOIN spots s ON s.id = h.spot_id
		 LEFT JOIN ratings rt ON rt.person_id = h.person_id AND rt.spot_id = h.spot_id
		 WHERE `+where+`
		 ORDER BY h.created_at DESC
		 LIMIT $2 OFFSET $3`,
		spotID, pageSize, (page-1)*pageSize,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list signals: %w", err)
	}
	defer rows.Close()

	var signals []model.SignalAdminItem
	for rows.Next() {
		var h model.SignalAdminItem
		if err := rows.Scan(&h.ID, &h.PersonID, &h.PersonName, &h.PersonPhone, &h.PersonPhotoURL, &h.Lat, &h.Lng, &h.Message, &h.PulseType, &h.CreatedAt, &h.ExpiresAt, &h.SpotID, &h.SpotTitle, &h.Score); err != nil {
			return nil, 0, fmt.Errorf("scan signal: %w", err)
		}
		signals = append(signals, h)
	}
	return signals, total, rows.Err()
}

// CountBySpot returns how many active pulses of each type a spot has, without who sent them.
func (r *PostgresSignalRepository) CountBySpot(ctx context.Context, spotID uuid.UUID) (model.SignalCounts, error) {
	var c model.SignalCounts
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FILTER (WHERE pulse_type = 1),
		        COUNT(*) FILTER (WHERE pulse_type = 2),
		        COUNT(*) FILTER (WHERE pulse_type = 3)
		 FROM signals
		 WHERE spot_id = $1 AND active = true AND expires_at > NOW()`,
		spotID,
	).Scan(&c.Interested, &c.Committed, &c.Here)
	if err != nil {
		return c, fmt.Errorf("count signals by spot: %w", err)
	}
	return c, nil
}

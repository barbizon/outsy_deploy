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

	if req.IsScheduled() {
		// Schedule mode: expires_at = end_date + end time
		endDate := *req.ScheduleEndDate
		err := r.pool.QueryRow(ctx,
			`INSERT INTO signals (person_id, spot_id, location, message, duration_minutes,
			                    schedule_date, schedule_end_date, schedule_start, schedule_end,
			                    expires_at)
			 VALUES ($1, $2, ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography, $5, 0,
			         $6::date, $7::date, $8::time, $9::time,
			         ($7 || ' ' || $9)::timestamp)
			 RETURNING id`,
			req.PersonID, req.SpotID, req.Lng, req.Lat, req.Message,
			*req.ScheduleDate, endDate, *req.ScheduleStart, *req.ScheduleEnd,
		).Scan(&id)
		if err != nil {
			return uuid.Nil, fmt.Errorf("insert scheduled signal: %w", err)
		}
	} else {
		// Duration mode (existing)
		err := r.pool.QueryRow(ctx,
			`INSERT INTO signals (person_id, spot_id, location, message, duration_minutes, expires_at)
			 VALUES ($1, $2, ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography, $5, $6, NOW() + make_interval(mins => $7))
			 RETURNING id`,
			req.PersonID, req.SpotID, req.Lng, req.Lat, req.Message, req.DurationMinutes, req.DurationMinutes,
		).Scan(&id)
		if err != nil {
			return uuid.Nil, fmt.Errorf("insert signal: %w", err)
		}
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

func (r *PostgresSignalRepository) FindByPerson(ctx context.Context, personID uuid.UUID) ([]model.SignalPersonItem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT h.id, h.spot_id, t.title, t.name, t.photo_url, t.activity_type,
		        ST_Y(h.location::geometry) AS lat, ST_X(h.location::geometry) AS lng,
		        h.message,
		        h.schedule_date::text, h.schedule_end_date::text, h.schedule_start::text, h.schedule_end::text,
		        h.created_at, h.expires_at, t.event_end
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
		if err := rows.Scan(&h.ID, &h.SpotID, &h.SpotTitle, &h.SpotName, &h.SpotPhotoURL, &h.ActivityType, &h.Lat, &h.Lng, &h.Message, &h.ScheduleDate, &h.ScheduleEndDate, &h.ScheduleStart, &h.ScheduleEnd, &h.CreatedAt, &h.ExpiresAt, &h.EventEnd); err != nil {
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
		        h.message,
		        h.schedule_date::text, h.schedule_end_date::text, h.schedule_start::text, h.schedule_end::text,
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
		if err := rows.Scan(&h.ID, &h.PersonID, &h.PersonName, &h.PersonPhone, &h.PersonPhotoURL, &h.Lat, &h.Lng, &h.Message, &h.ScheduleDate, &h.ScheduleEndDate, &h.ScheduleStart, &h.ScheduleEnd, &h.CreatedAt, &h.ExpiresAt); err != nil {
			return nil, fmt.Errorf("scan signal: %w", err)
		}
		signals = append(signals, h)
	}
	return signals, rows.Err()
}

package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

type PostgresSignalHistoryRepository struct {
	pool *pgxpool.Pool
}

func NewSignalHistoryRepository(pool *pgxpool.Pool) *PostgresSignalHistoryRepository {
	return &PostgresSignalHistoryRepository{pool: pool}
}

func (r *PostgresSignalHistoryRepository) MoveToHistory(ctx context.Context) (int64, error) {
	ct, err := r.pool.Exec(ctx,
		`WITH moved AS (
			DELETE FROM signals
			WHERE active = false OR expires_at <= NOW()
			RETURNING id, person_id, spot_id, location, message,
			          created_at, expires_at, active
		)
		INSERT INTO signals_history (id, person_id, spot_id, location, message,
		                           created_at, expires_at, reason)
		SELECT id, person_id, spot_id, location, message,
		       created_at, expires_at,
		       CASE WHEN active = false THEN 'cancelled' ELSE 'expired' END
		FROM moved`)
	if err != nil {
		return 0, fmt.Errorf("move to history: %w", err)
	}
	return ct.RowsAffected(), nil
}

func (r *PostgresSignalHistoryRepository) ListOlderThan(ctx context.Context, olderThanDays int) ([]model.SignalHistoryItem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT hh.id, hh.person_id, c.name, hh.spot_id, t.title,
		        ST_Y(hh.location::geometry) AS lat, ST_X(hh.location::geometry) AS lng,
		        hh.message,
		        hh.created_at, hh.expires_at,
		        hh.reason, hh.moved_at
		 FROM signals_history hh
		 JOIN persons c ON c.id = hh.person_id
		 JOIN spots t ON t.id = hh.spot_id
		 WHERE hh.moved_at < NOW() - make_interval(days => $1)
		 ORDER BY hh.moved_at DESC`,
		olderThanDays)
	if err != nil {
		return nil, fmt.Errorf("list older than: %w", err)
	}
	defer rows.Close()

	var items []model.SignalHistoryItem
	for rows.Next() {
		var h model.SignalHistoryItem
		if err := rows.Scan(
			&h.ID, &h.PersonID, &h.PersonName, &h.SpotID, &h.SpotTitle,
			&h.Lat, &h.Lng, &h.Message,
			&h.CreatedAt, &h.ExpiresAt, &h.Reason, &h.MovedAt,
		); err != nil {
			return nil, fmt.Errorf("scan signal history: %w", err)
		}
		items = append(items, h)
	}
	return items, rows.Err()
}

func (r *PostgresSignalHistoryRepository) CleanHistory(ctx context.Context, olderThanDays int) (int64, error) {
	ct, err := r.pool.Exec(ctx,
		`DELETE FROM signals_history WHERE moved_at < NOW() - make_interval(days => $1)`,
		olderThanDays)
	if err != nil {
		return 0, fmt.Errorf("clean history: %w", err)
	}
	return ct.RowsAffected(), nil
}

func (r *PostgresSignalHistoryRepository) List(ctx context.Context, filter model.SignalHistoryFilter) ([]model.SignalHistoryItem, int, error) {
	var (
		conditions []string
		args       []any
		argIdx     = 1
	)

	if filter.PersonID != nil {
		conditions = append(conditions, fmt.Sprintf("hh.person_id = $%d", argIdx))
		args = append(args, *filter.PersonID)
		argIdx++
	}
	if filter.SpotID != nil {
		conditions = append(conditions, fmt.Sprintf("hh.spot_id = $%d", argIdx))
		args = append(args, *filter.SpotID)
		argIdx++
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count
	var total int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM signals_history hh %s`, where)
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count signal history: %w", err)
	}

	// Data
	dataQuery := fmt.Sprintf(
		`SELECT hh.id, hh.person_id, c.name, hh.spot_id, t.title,
		        ST_Y(hh.location::geometry) AS lat, ST_X(hh.location::geometry) AS lng,
		        hh.message,
		        hh.created_at, hh.expires_at,
		        hh.reason, hh.moved_at
		 FROM signals_history hh
		 JOIN persons c ON c.id = hh.person_id
		 JOIN spots t ON t.id = hh.spot_id
		 %s
		 ORDER BY hh.moved_at DESC
		 LIMIT $%d OFFSET $%d`,
		where, argIdx, argIdx+1)

	args = append(args, filter.GetPageSize(), filter.GetOffset())

	rows, err := r.pool.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query signal history: %w", err)
	}
	defer rows.Close()

	var items []model.SignalHistoryItem
	for rows.Next() {
		var h model.SignalHistoryItem
		if err := rows.Scan(
			&h.ID, &h.PersonID, &h.PersonName, &h.SpotID, &h.SpotTitle,
			&h.Lat, &h.Lng, &h.Message,
			&h.CreatedAt, &h.ExpiresAt, &h.Reason, &h.MovedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan signal history: %w", err)
		}
		items = append(items, h)
	}
	return items, total, rows.Err()
}

// pastSignals are the pulses a person saw through to the end: the ones that ran out, whether they
// are still in signals or were already moved to the history table. Cancelled pulses are left out.
const pastSignals = `(
	SELECT id, person_id, spot_id, location, message, created_at, expires_at, expires_at AS moved_at
	FROM signals WHERE person_id = $1 AND active = true AND expires_at <= NOW()
	UNION ALL
	SELECT id, person_id, spot_id, location, message, created_at, expires_at, moved_at
	FROM signals_history WHERE person_id = $1 AND reason = 'expired'
)`

// ListPast is a person's own list of spots they took part in that are over for them, newest first,
// each with the rating they gave the spot.
func (r *PostgresSignalHistoryRepository) ListPast(ctx context.Context, personID uuid.UUID, page, pageSize int) ([]model.SignalHistoryItem, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM `+pastSignals+` hh`, personID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count past signals: %w", err)
	}
	rows, err := r.pool.Query(ctx,
		`SELECT hh.id, hh.person_id, c.name, hh.spot_id, CASE WHEN t.title <> '' THEN t.title ELSE t.name END,
		        ST_Y(hh.location::geometry), ST_X(hh.location::geometry),
		        hh.message, hh.created_at, hh.expires_at, hh.moved_at, COALESCE(rt.score, 0)
		 FROM `+pastSignals+` hh
		 JOIN persons c ON c.id = hh.person_id
		 JOIN spots t ON t.id = hh.spot_id
		 LEFT JOIN ratings rt ON rt.person_id = hh.person_id AND rt.spot_id = hh.spot_id
		 ORDER BY hh.expires_at DESC
		 LIMIT $2 OFFSET $3`,
		personID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list past signals: %w", err)
	}
	defer rows.Close()

	items := []model.SignalHistoryItem{}
	for rows.Next() {
		h := model.SignalHistoryItem{Reason: "expired"}
		if err := rows.Scan(&h.ID, &h.PersonID, &h.PersonName, &h.SpotID, &h.SpotTitle, &h.Lat, &h.Lng,
			&h.Message, &h.CreatedAt, &h.ExpiresAt, &h.MovedAt, &h.MyScore); err != nil {
			return nil, 0, fmt.Errorf("scan past signal: %w", err)
		}
		items = append(items, h)
	}
	return items, total, rows.Err()
}

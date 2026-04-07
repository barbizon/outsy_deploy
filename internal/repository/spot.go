package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

type PostgresSpotRepository struct {
	pool *pgxpool.Pool
}

func NewSpotRepository(pool *pgxpool.Pool) *PostgresSpotRepository {
	return &PostgresSpotRepository{pool: pool}
}

func (r *PostgresSpotRepository) Create(ctx context.Context, req model.RegisterSpotRequest) (uuid.UUID, error) {
	var id uuid.UUID
	if req.OwnerID != uuid.Nil {
		err := r.pool.QueryRow(ctx,
			`INSERT INTO spots (name, phone, email, title, message, working_hours, owner_id, activity_type, event_start, event_end)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
			req.Name, req.Phone, req.Email, req.Title, req.Message, req.WorkingHours, req.OwnerID,
			req.ActivityType, req.EventStart, req.EventEnd,
		).Scan(&id)
		if err != nil {
			return uuid.Nil, fmt.Errorf("insert spot: %w", err)
		}
	} else {
		err := r.pool.QueryRow(ctx,
			`INSERT INTO spots (name, phone, email, title, message, working_hours, activity_type, event_start, event_end)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
			req.Name, req.Phone, req.Email, req.Title, req.Message, req.WorkingHours,
			req.ActivityType, req.EventStart, req.EventEnd,
		).Scan(&id)
		if err != nil {
			return uuid.Nil, fmt.Errorf("insert spot: %w", err)
		}
	}
	return id, nil
}

func (r *PostgresSpotRepository) Update(ctx context.Context, id uuid.UUID, req model.UpdateSpotRequest) error {
	query := `UPDATE spots SET name = $2, phone = $3, email = $4, title = $5, message = $6, working_hours = $7`
	args := []any{id, req.Name, req.Phone, req.Email, req.Title, req.Message, req.WorkingHours}
	argIdx := 8

	if req.EventStart != nil {
		query += fmt.Sprintf(", event_start = $%d", argIdx)
		args = append(args, *req.EventStart)
		argIdx++
	}
	if req.EventEnd != nil {
		query += fmt.Sprintf(", event_end = $%d", argIdx)
		args = append(args, *req.EventEnd)
		argIdx++
	}

	query += `, updated_at = NOW() WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update spot: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("spot not found: %s", id)
	}
	return nil
}

func (r *PostgresSpotRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Spot, error) {
	var t model.Spot
	err := r.pool.QueryRow(ctx,
		`SELECT id, owner_id, name, phone, email, title, message, active, working_hours,
		        ST_Y(location::geometry), ST_X(location::geometry),
		        photo_url, activity_type, event_start, event_end, archived_at, updated_at, created_at
		 FROM spots WHERE id = $1`,
		id,
	).Scan(&t.ID, &t.OwnerID, &t.Name, &t.Phone, &t.Email, &t.Title, &t.Message, &t.Active, &t.WorkingHours,
		&t.Lat, &t.Lng, &t.PhotoURL,
		&t.ActivityType, &t.EventStart, &t.EventEnd,
		&t.ArchivedAt, &t.UpdatedAt, &t.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find spot: %w", err)
	}
	return &t, nil
}

func (r *PostgresSpotRepository) FindByPhoneAndEmail(ctx context.Context, phone, email string) (*model.Spot, error) {
	var t model.Spot
	err := r.pool.QueryRow(ctx,
		`SELECT id, owner_id, name, phone, email, title, message, active, working_hours,
		        ST_Y(location::geometry), ST_X(location::geometry),
		        photo_url, activity_type, event_start, event_end, updated_at, created_at
		 FROM spots WHERE phone = $1 AND email = $2 LIMIT 1`,
		phone, email,
	).Scan(&t.ID, &t.OwnerID, &t.Name, &t.Phone, &t.Email, &t.Title, &t.Message, &t.Active, &t.WorkingHours,
		&t.Lat, &t.Lng, &t.PhotoURL,
		&t.ActivityType, &t.EventStart, &t.EventEnd,
		&t.UpdatedAt, &t.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find spot by phone and email: %w", err)
	}
	return &t, nil
}

func (r *PostgresSpotRepository) UpdateStatus(ctx context.Context, id uuid.UUID, active bool) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE spots SET active = $1, updated_at = NOW() WHERE id = $2`,
		active, id,
	)
	if err != nil {
		return fmt.Errorf("update spot status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("spot not found: %s", id)
	}
	return nil
}

func (r *PostgresSpotRepository) UpdateLocation(ctx context.Context, id uuid.UUID, lat, lng float64) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE spots
		 SET location = ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography,
		     updated_at = NOW()
		 WHERE id = $3`,
		lng, lat, id,
	)
	if err != nil {
		return fmt.Errorf("update spot location: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("spot not found: %s", id)
	}
	return nil
}

func (r *PostgresSpotRepository) FindNearby(ctx context.Context, lat, lng, radiusKm float64, activeFilter *bool, page, pageSize int, excludeOwner *uuid.UUID) ([]model.SpotNearby, int, error) {
	radiusMeters := radiusKm * 1000
	offset := (page - 1) * pageSize

	baseWhere := `location IS NOT NULL
		   AND archived_at IS NULL
		   AND ST_DWithin(location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3)
		   AND (activity_type != 'static' OR event_end > NOW())`

	args := []any{lng, lat, radiusMeters}
	if activeFilter != nil {
		baseWhere += fmt.Sprintf(" AND active = $%d", len(args)+1)
		args = append(args, *activeFilter)
	}
	if excludeOwner != nil {
		baseWhere += fmt.Sprintf(" AND (owner_id IS NULL OR owner_id != $%d)", len(args)+1)
		args = append(args, *excludeOwner)
	}

	// Count total
	var total int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM spots WHERE %s`, baseWhere)
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count nearby spots: %w", err)
	}

	// Fetch page
	dataQuery := fmt.Sprintf(
		`SELECT s.id, s.name, COALESCE(p.name, s.name) AS owner_name, s.phone, s.email, s.title, s.message, s.active,
		        ST_Y(s.location::geometry) AS lat,
		        ST_X(s.location::geometry) AS lng,
		        ST_Distance(s.location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) / 1000.0 AS distance_km,
		        s.photo_url, COALESCE(p.photo_url, '') AS owner_photo_url, s.working_hours, s.activity_type, s.event_start, s.event_end
		 FROM spots s
		 LEFT JOIN persons p ON s.owner_id = p.id
		 WHERE %s
		 ORDER BY distance_km
		 LIMIT %d OFFSET %d`,
		baseWhere, pageSize, offset,
	)

	rows, err := r.pool.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query nearby spots: %w", err)
	}
	defer rows.Close()

	var spots []model.SpotNearby
	for rows.Next() {
		var t model.SpotNearby
		if err := rows.Scan(&t.ID, &t.Name, &t.OwnerName, &t.Phone, &t.Email, &t.Title, &t.Message, &t.Active, &t.Lat, &t.Lng, &t.Distance, &t.PhotoURL, &t.OwnerPhotoURL, &t.WorkingHours, &t.ActivityType, &t.EventStart, &t.EventEnd); err != nil {
			return nil, 0, fmt.Errorf("scan spot: %w", err)
		}
		t.Phone = model.MaskPhone(t.Phone)
		t.Email = model.MaskEmail(t.Email)
		spots = append(spots, t)
	}
	return spots, total, rows.Err()
}

func (r *PostgresSpotRepository) List(ctx context.Context, q string, activeFilter *bool, page, pageSize int) ([]model.SpotListItem, int, error) {
	offset := (page - 1) * pageSize

	where := "1=1"
	var args []any
	argIdx := 1
	if activeFilter != nil {
		where += fmt.Sprintf(" AND active = $%d", argIdx)
		args = append(args, *activeFilter)
		argIdx++
	}
	if q != "" {
		where += fmt.Sprintf(" AND title ILIKE $%d", argIdx)
		args = append(args, "%"+q+"%")
		argIdx++
	}

	var total int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM spots WHERE %s`, where)
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count spots: %w", err)
	}

	dataQuery := fmt.Sprintf(
		`SELECT id, name, phone, email, title, message, active,
		        ST_Y(location::geometry) AS lat,
		        ST_X(location::geometry) AS lng,
		        photo_url, working_hours, activity_type, event_start, event_end, archived_at, updated_at, created_at
		 FROM spots
		 WHERE %s
		 ORDER BY created_at DESC
		 LIMIT %d OFFSET %d`,
		where, pageSize, offset,
	)

	rows, err := r.pool.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list spots: %w", err)
	}
	defer rows.Close()

	var spots []model.SpotListItem
	for rows.Next() {
		var t model.SpotListItem
		if err := rows.Scan(&t.ID, &t.Name, &t.Phone, &t.Email, &t.Title, &t.Message, &t.Active, &t.Lat, &t.Lng, &t.PhotoURL, &t.WorkingHours, &t.ActivityType, &t.EventStart, &t.EventEnd, &t.ArchivedAt, &t.UpdatedAt, &t.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan spot: %w", err)
		}
		spots = append(spots, t)
	}
	return spots, total, rows.Err()
}

func (r *PostgresSpotRepository) FindByOwner(ctx context.Context, ownerID uuid.UUID, archived bool) ([]model.Spot, error) {
	archiveFilter := "AND archived_at IS NULL"
	if archived {
		archiveFilter = "AND archived_at IS NOT NULL"
	}
	query := fmt.Sprintf(
		`SELECT id, owner_id, name, phone, email, title, message, active, working_hours,
		        ST_Y(location::geometry), ST_X(location::geometry),
		        photo_url, activity_type, event_start, event_end, archived_at, updated_at, created_at
		 FROM spots WHERE owner_id = $1 %s
		 ORDER BY created_at DESC`, archiveFilter)
	rows, err := r.pool.Query(ctx, query, ownerID)
	if err != nil {
		return nil, fmt.Errorf("find spots by owner: %w", err)
	}
	defer rows.Close()

	var spots []model.Spot
	for rows.Next() {
		var t model.Spot
		if err := rows.Scan(&t.ID, &t.OwnerID, &t.Name, &t.Phone, &t.Email, &t.Title, &t.Message, &t.Active, &t.WorkingHours,
			&t.Lat, &t.Lng, &t.PhotoURL, &t.ActivityType, &t.EventStart, &t.EventEnd, &t.ArchivedAt, &t.UpdatedAt, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan spot: %w", err)
		}
		spots = append(spots, t)
	}
	return spots, rows.Err()
}

func (r *PostgresSpotRepository) DeactivateSiblings(ctx context.Context, spotID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE spots SET active = false, updated_at = NOW()
		 WHERE owner_id = (SELECT owner_id FROM spots WHERE id = $1)
		   AND id != $1 AND active = true`,
		spotID,
	)
	if err != nil {
		return fmt.Errorf("deactivate siblings: %w", err)
	}
	return nil
}

func (r *PostgresSpotRepository) Archive(ctx context.Context, spotID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE spots SET archived_at = NOW(), active = false, updated_at = NOW() WHERE id = $1 AND archived_at IS NULL`,
		spotID,
	)
	if err != nil {
		return fmt.Errorf("archive spot: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("spot not found or already archived: %s", spotID)
	}
	return nil
}


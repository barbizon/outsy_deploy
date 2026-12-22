package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
	categories := nonNilStrings(req.Categories)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)

	if req.OwnerID != uuid.Nil {
		err = tx.QueryRow(ctx,
			`INSERT INTO spots (name, phone, email, title, message, categories, working_hours, owner_id, activity_type, event_start, event_end, is_private, location_name, held, unannounced)
			 VALUES ($1, $2, $3, $4, $5, $13, $6, $7, $8, $9, $10, $11, $12, $14, $14) RETURNING id`,
			req.Name, req.Phone, req.Email, req.Title, req.Message, req.WorkingHours, req.OwnerID,
			req.ActivityType, req.EventStart, req.EventEnd, req.IsPrivate, req.LocationName, categories, req.Held,
		).Scan(&id)
	} else {
		err = tx.QueryRow(ctx,
			`INSERT INTO spots (name, phone, email, title, message, categories, working_hours, activity_type, event_start, event_end, is_private, location_name)
			 VALUES ($1, $2, $3, $4, $5, $11, $6, $7, $8, $9, $10) RETURNING id`,
			req.Name, req.Phone, req.Email, req.Title, req.Message, req.WorkingHours,
			req.ActivityType, req.EventStart, req.EventEnd, req.IsPrivate, req.LocationName, categories,
		).Scan(&id)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert spot: %w", err)
	}

	if len(req.CircleIDs) > 0 {
		batch := &pgx.Batch{}
		for _, cid := range req.CircleIDs {
			batch.Queue(`INSERT INTO spot_circles (spot_id, circle_id) VALUES ($1, $2)`, id, cid)
		}
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return uuid.Nil, fmt.Errorf("insert spot circles: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (r *PostgresSpotRepository) Update(ctx context.Context, id uuid.UUID, req model.UpdateSpotRequest) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `UPDATE spots SET name = $2, phone = $3, email = $4, title = $5, message = $6, working_hours = $7, is_private = $8, location_name = $9, categories = $10`
	args := []any{id, req.Name, req.Phone, req.Email, req.Title, req.Message, req.WorkingHours, req.IsPrivate, req.LocationName, nonNilStrings(req.Categories)}
	argIdx := 11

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

	tag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update spot: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("spot not found: %s", id)
	}

	// Update circles
	_, err = tx.Exec(ctx, `DELETE FROM spot_circles WHERE spot_id = $1`, id)
	if err != nil {
		return fmt.Errorf("clear spot circles: %w", err)
	}

	if len(req.CircleIDs) > 0 {
		batch := &pgx.Batch{}
		for _, cid := range req.CircleIDs {
			batch.Queue(`INSERT INTO spot_circles (spot_id, circle_id) VALUES ($1, $2)`, id, cid)
		}
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return fmt.Errorf("insert spot circles: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *PostgresSpotRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Spot, error) {
	var t model.Spot
	err := r.pool.QueryRow(ctx,
		`SELECT s.id, s.owner_id, s.is_private, s.name, s.phone, s.email, s.title, s.message, s.categories, s.active, s.working_hours,
		        ST_Y(s.location::geometry), ST_X(s.location::geometry), COALESCE(s.location_name, ''),
		        s.photo_url, s.activity_type, s.event_start, s.event_end, s.archived_at, s.updated_at, s.created_at, s.host_note, s.held, s.unannounced,
		        COALESCE(usi.user_config->>'caption', '') AS custom_marker_caption,
		        COALESCE(usi.user_config->>'marker_url', '') AS custom_marker_url
		 FROM spots s
		 LEFT JOIN user_service_instances usi ON s.owner_id = usi.user_id 
		      AND usi.service_key = 'custom_marker' 
		      AND usi.active = true 
		      AND (usi.from_date IS NULL OR usi.from_date <= CURRENT_DATE) 
		      AND (usi.to_date IS NULL OR usi.to_date >= CURRENT_DATE)
		 WHERE s.id = $1`,
		id,
	).Scan(&t.ID, &t.OwnerID, &t.IsPrivate, &t.Name, &t.Phone, &t.Email, &t.Title, &t.Message, &t.Categories, &t.Active, &t.WorkingHours,
		&t.Lat, &t.Lng, &t.LocationName, &t.PhotoURL,
		&t.ActivityType, &t.EventStart, &t.EventEnd,
		&t.ArchivedAt, &t.UpdatedAt, &t.CreatedAt, &t.HostNote, &t.Held, &t.Unannounced,
		&t.CustomMarkerCaption, &t.CustomMarkerURL)
	if err != nil {
		return nil, fmt.Errorf("find spot: %w", err)
	}
	return &t, nil
}

// SetHostNote saves the host's note to everyone coming.
func (r *PostgresSpotRepository) SetHostNote(ctx context.Context, id uuid.UUID, note string) error {
	if _, err := r.pool.Exec(ctx, `UPDATE spots SET host_note = $2, updated_at = NOW() WHERE id = $1`, id, note); err != nil {
		return fmt.Errorf("set host note: %w", err)
	}
	return nil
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

func (r *PostgresSpotRepository) UpdateLocation(ctx context.Context, id uuid.UUID, lat, lng float64, locationName string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE spots
		 SET location = ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography,
		     location_name = $4,
		     updated_at = NOW()
		 WHERE id = $3`,
		lng, lat, id, locationName,
	)
	if err != nil {
		return fmt.Errorf("update spot location: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("spot not found: %s", id)
	}
	return nil
}

func (r *PostgresSpotRepository) visibilityWhere(currentPersonID *uuid.UUID, args *[]any) string {
	if currentPersonID == nil {
		return "" // Admin sees everything
	}
	*args = append(*args, *currentPersonID)
	me := fmt.Sprintf("$%d", len(*args))
	return fmt.Sprintf(` AND (
		is_private = false 
		OR owner_id = %[1]s 
		OR EXISTS (
			SELECT 1 FROM spot_circles sc
			JOIN circle_members cm ON sc.circle_id = cm.circle_id
			WHERE sc.spot_id = s.id AND cm.person_id = %[1]s
		)
	) AND (s.held = false OR s.owner_id = %[1]s) AND `+ownerNotLocked+` AND NOT `, me) + fmt.Sprintf(blockedBetween, me, "s.owner_id")
}

// ownerNotLocked keeps out the spots (alias s) of a person the team locked.
const ownerNotLocked = `NOT EXISTS (SELECT 1 FROM persons lp WHERE lp.id = s.owner_id AND lp.locked)`

// CanSee tells whether a person may see a spot, by the same rule as the map.
// uuid.Nil is someone who is not signed in: they see public spots only.
func (r *PostgresSpotRepository) CanSee(ctx context.Context, spotID, personID uuid.UUID) (bool, error) {
	args := []any{spotID}
	where := `s.id = $1` + r.visibilityWhere(&personID, &args)
	var ok bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM spots s WHERE `+where+`)`, args...).Scan(&ok); err != nil {
		return false, fmt.Errorf("check spot visibility: %w", err)
	}
	return ok, nil
}

func (r *PostgresSpotRepository) FindNearby(ctx context.Context, lat, lng, radiusKm float64, q string, activeFilter *bool, page, pageSize int, excludeOwner *uuid.UUID, currentPersonID *uuid.UUID) ([]model.SpotNearby, int, error) {
	radiusMeters := radiusKm * 1000
	offset := (page - 1) * pageSize

	baseWhere := `s.location IS NOT NULL
		   AND s.archived_at IS NULL
		   AND ST_DWithin(s.location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3)
		   AND (s.activity_type != 'static' OR s.event_end > NOW())`

	args := []any{lng, lat, radiusMeters}
	
	baseWhere += r.visibilityWhere(currentPersonID, &args)

	if activeFilter != nil {
		baseWhere += fmt.Sprintf(" AND s.active = $%d", len(args)+1)
		args = append(args, *activeFilter)
	}
	if excludeOwner != nil {
		baseWhere += fmt.Sprintf(" AND (s.owner_id IS NULL OR s.owner_id != $%d)", len(args)+1)
		args = append(args, *excludeOwner)
	}
	if q != "" {
		baseWhere += fmt.Sprintf(" AND (s.title ILIKE $%d OR s.name ILIKE $%d OR EXISTS (SELECT 1 FROM unnest(s.categories) AS c WHERE c ILIKE $%d))", len(args)+1, len(args)+1, len(args)+1)
		args = append(args, "%"+q+"%")
	}

	// Count total
	var total int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM spots s WHERE %s`, baseWhere)
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count nearby spots: %w", err)
	}

	// Fetch page
	dataQuery := fmt.Sprintf(
		`SELECT s.id, s.owner_id, s.is_private, s.name, COALESCE(p.name, s.name) AS owner_name, s.phone, s.email, s.title, s.message, s.categories, s.active,
		        ST_Y(s.location::geometry) AS lat,
		        ST_X(s.location::geometry) AS lng,
		        COALESCE(s.location_name, ''),
		        ST_Distance(s.location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) / 1000.0 AS distance_km,
		        s.photo_url, COALESCE(p.photo_url, '') AS owner_photo_url, s.working_hours, s.activity_type, s.event_start, s.event_end, s.host_note,
		        (COALESCE(usi.user_config, '{}'::jsonb) || jsonb_build_object('system', COALESCE(us.config->'system', '{}'::jsonb))) AS custom_marker
		 FROM spots s
		 LEFT JOIN persons p ON s.owner_id = p.id
		 LEFT JOIN user_service_instances usi ON s.owner_id = usi.user_id 
		      AND usi.service_key = 'custom_marker' 
		      AND usi.active = true 
		      AND (usi.from_date IS NULL OR usi.from_date <= CURRENT_DATE) 
		      AND (usi.to_date IS NULL OR usi.to_date >= CURRENT_DATE)
		 LEFT JOIN business_services bs ON bs.key = 'custom_marker'
		 LEFT JOIN user_services us ON us.user_id = s.owner_id AND us.service_id = bs.id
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
		if err := rows.Scan(&t.ID, &t.OwnerID, &t.IsPrivate, &t.Name, &t.OwnerName, &t.Phone, &t.Email, &t.Title, &t.Message, &t.Categories, &t.Active, &t.Lat, &t.Lng, &t.LocationName, &t.Distance, &t.PhotoURL, &t.OwnerPhotoURL, &t.WorkingHours, &t.ActivityType, &t.EventStart, &t.EventEnd, &t.HostNote, &t.CustomMarker); err != nil {
			return nil, 0, fmt.Errorf("scan spot: %w", err)
		}
		t.Phone = model.MaskPhone(t.Phone)
		t.Email = model.MaskEmail(t.Email)
		spots = append(spots, t)
	}
	return spots, total, rows.Err()
}

// spotStateWhere is the " AND ..." condition on spots s for a state as the map sees it:
// "active" (running now), "upcoming" (starts later), "inactive" (off, taken down or over); "" is all.
func spotStateWhere(state string) string {
	const shown = "s.active AND s.archived_at IS NULL"
	const upcoming = "(s.activity_type = 'static' AND s.event_start > NOW())"
	const over = "(s.activity_type = 'static' AND s.event_end <= NOW())"
	switch state {
	case "active":
		return " AND " + shown + " AND NOT " + upcoming + " AND NOT " + over
	case "upcoming":
		return " AND " + shown + " AND " + upcoming
	case "inactive":
		return " AND NOT (" + shown + " AND NOT " + over + ")"
	}
	return ""
}

// List is the admin list. state narrows it as the map sees spots: "active" (running now),
// "upcoming" (starts later), "inactive" (off, taken down or over); "" lists all.
func (r *PostgresSpotRepository) List(ctx context.Context, q string, state string, page, pageSize int, currentPersonID *uuid.UUID) ([]model.SpotListItem, int, error) {
	offset := (page - 1) * pageSize

	where := "1=1"
	var args []any
	
	where += r.visibilityWhere(currentPersonID, &args)

	argIdx := len(args) + 1
	where += spotStateWhere(state)
	if q != "" {
		where += fmt.Sprintf(" AND title ILIKE $%d", argIdx)
		args = append(args, "%"+q+"%")
		argIdx++
	}

	var total int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM spots s WHERE %s`, where)
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count spots: %w", err)
	}

	dataQuery := fmt.Sprintf(
		`SELECT s.id, s.owner_id, s.is_private, s.name, s.phone, s.email, s.title, s.message, s.categories, s.active,
		        ST_Y(s.location::geometry) AS lat,
		        ST_X(s.location::geometry) AS lng,
		        COALESCE(s.location_name, ''),
		        s.photo_url, s.working_hours, s.activity_type, s.event_start, s.event_end, s.archived_at, s.updated_at, s.created_at,
		        COALESCE((SELECT AVG(score)::float FROM ratings WHERE spot_id = s.id), 0),
		        (SELECT COUNT(*) FROM ratings WHERE spot_id = s.id)
		 FROM spots s
		 WHERE %s
		 ORDER BY s.created_at DESC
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
		if err := rows.Scan(&t.ID, &t.OwnerID, &t.IsPrivate, &t.Name, &t.Phone, &t.Email, &t.Title, &t.Message, &t.Categories, &t.Active, &t.Lat, &t.Lng, &t.LocationName, &t.PhotoURL, &t.WorkingHours, &t.ActivityType, &t.EventStart, &t.EventEnd, &t.ArchivedAt, &t.UpdatedAt, &t.CreatedAt, &t.AvgScore, &t.RatingCount); err != nil {
			return nil, 0, fmt.Errorf("scan spot: %w", err)
		}
		spots = append(spots, t)
	}
	return spots, total, rows.Err()
}

func (r *PostgresSpotRepository) FindByOwner(ctx context.Context, ownerID uuid.UUID) ([]model.Spot, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, owner_id, is_private, name, phone, email, title, message, categories, active, working_hours,
		        ST_Y(location::geometry), ST_X(location::geometry), COALESCE(location_name, ''),
		        photo_url, activity_type, event_start, event_end, archived_at, updated_at, created_at, host_note, held
		 FROM spots WHERE owner_id = $1
		   AND archived_at IS NULL
		   AND (event_end IS NULL OR event_end > NOW())
		 ORDER BY created_at DESC`, ownerID)
	if err != nil {
		return nil, fmt.Errorf("find spots by owner: %w", err)
	}
	defer rows.Close()

	var spots []model.Spot
	for rows.Next() {
		var t model.Spot
		if err := rows.Scan(&t.ID, &t.OwnerID, &t.IsPrivate, &t.Name, &t.Phone, &t.Email, &t.Title, &t.Message, &t.Categories, &t.Active, &t.WorkingHours,
			&t.Lat, &t.Lng, &t.LocationName, &t.PhotoURL, &t.ActivityType, &t.EventStart, &t.EventEnd, &t.ArchivedAt, &t.UpdatedAt, &t.CreatedAt, &t.HostNote, &t.Held); err != nil {
			return nil, fmt.Errorf("scan spot: %w", err)
		}
		spots = append(spots, t)
	}
	return spots, rows.Err()
}

func (r *PostgresSpotRepository) FindHistory(ctx context.Context, ownerID uuid.UUID) ([]model.Spot, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, owner_id, is_private, name, phone, email, title, message, categories, active, working_hours,
		        ST_Y(location::geometry), ST_X(location::geometry), COALESCE(location_name, ''),
		        photo_url, activity_type, event_start, event_end, archived_at, updated_at, created_at
		 FROM spots WHERE owner_id = $1
		   AND (archived_at IS NOT NULL OR (event_end IS NOT NULL AND event_end < NOW()))
		 ORDER BY COALESCE(archived_at, event_end) DESC`, ownerID)
	if err != nil {
		return nil, fmt.Errorf("find spot history: %w", err)
	}
	defer rows.Close()

	var spots []model.Spot
	for rows.Next() {
		var t model.Spot
		if err := rows.Scan(&t.ID, &t.OwnerID, &t.IsPrivate, &t.Name, &t.Phone, &t.Email, &t.Title, &t.Message, &t.Categories, &t.Active, &t.WorkingHours,
			&t.Lat, &t.Lng, &t.LocationName, &t.PhotoURL, &t.ActivityType, &t.EventStart, &t.EventEnd, &t.ArchivedAt, &t.UpdatedAt, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan spot history: %w", err)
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

func (r *PostgresSpotRepository) Undrop(ctx context.Context, spotID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE spots SET archived_at = NOW(), active = false, updated_at = NOW() WHERE id = $1 AND archived_at IS NULL`,
		spotID,
	)
	if err != nil {
		return fmt.Errorf("undrop spot: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("spot not found or already undropped: %s", spotID)
	}
	return nil
}

func (r *PostgresSpotRepository) SetCircles(ctx context.Context, spotID uuid.UUID, circleIDs []uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `DELETE FROM spot_circles WHERE spot_id = $1`, spotID)
	if err != nil {
		return fmt.Errorf("clear spot circles: %w", err)
	}

	if len(circleIDs) > 0 {
		batch := &pgx.Batch{}
		for _, cid := range circleIDs {
			batch.Queue(`INSERT INTO spot_circles (spot_id, circle_id) VALUES ($1, $2)`, spotID, cid)
		}
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return fmt.Errorf("insert spot circles: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *PostgresSpotRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Delete related records in order to respect FK constraints
	relatedTables := []string{
		"signals",
		"signals_history",
		"ratings",
		"spot_circles",
	}

	for _, table := range relatedTables {
		_, err = tx.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE spot_id = $1`, table), id)
		if err != nil {
			return fmt.Errorf("delete from %s: %w", table, err)
		}
	}

	// Finally delete the spot itself
	tag, err := tx.Exec(ctx, `DELETE FROM spots WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete spot: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("spot not found: %s", id)
	}

	return tx.Commit(ctx)
}

func (r *PostgresSpotRepository) BulkDelete(ctx context.Context, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Delete related records for all spots
	relatedTables := []string{
		"signals",
		"signals_history",
		"ratings",
		"spot_circles",
	}

	for _, table := range relatedTables {
		_, err = tx.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE spot_id = ANY($1)`, table), ids)
		if err != nil {
			return fmt.Errorf("bulk delete from %s: %w", table, err)
		}
	}

	// Finally delete the spots themselves
	_, err = tx.Exec(ctx, `DELETE FROM spots WHERE id = ANY($1)`, ids)
	if err != nil {
		return fmt.Errorf("bulk delete spots: %w", err)
	}

	return tx.Commit(ctx)
}

// nonNilStrings makes a nil slice an empty one so it is stored as '{}' rather than NULL.
func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

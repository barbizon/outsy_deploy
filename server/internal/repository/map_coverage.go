package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

type PostgresMapCoverageRepository struct {
	pool *pgxpool.Pool
}

func NewMapCoverageRepository(pool *pgxpool.Pool) *PostgresMapCoverageRepository {
	return &PostgresMapCoverageRepository{pool: pool}
}

// ErrMapSourceNotFound is returned when no hosted map has the given ID.
var ErrMapSourceNotFound = errors.New("map source not found")

// RecordMissing counts one view outside our map files: a new row for a new city, one more hit for a known one.
func (r *PostgresMapCoverageRepository) RecordMissing(ctx context.Context, country, city string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO map_missing_areas (country, city) VALUES ($1, $2)
		 ON CONFLICT (country, city) DO UPDATE SET hits = map_missing_areas.hits + 1, last_seen = NOW()`,
		country, city,
	)
	if err != nil {
		return fmt.Errorf("record missing map area: %w", err)
	}
	return nil
}

// DeleteMissing drops a city's request; the next view there starts a new count.
func (r *PostgresMapCoverageRepository) DeleteMissing(ctx context.Context, id uuid.UUID) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM map_missing_areas WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete missing map area: %w", err)
	}
	return nil
}

// ListMissing returns the uncovered cities, most viewed first.
func (r *PostgresMapCoverageRepository) ListMissing(ctx context.Context) ([]model.MapMissingArea, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, country, city, hits, first_seen, last_seen FROM map_missing_areas ORDER BY hits DESC, last_seen DESC`)
	if err != nil {
		return nil, fmt.Errorf("list missing map areas: %w", err)
	}
	defer rows.Close()

	var areas []model.MapMissingArea
	for rows.Next() {
		var a model.MapMissingArea
		if err := rows.Scan(&a.ID, &a.Country, &a.City, &a.Hits, &a.FirstSeen, &a.LastSeen); err != nil {
			return nil, fmt.Errorf("scan missing map area: %w", err)
		}
		areas = append(areas, a)
	}
	return areas, rows.Err()
}

const mapSourceColumns = `id, name, url, version, active, country, city, status, file, size_bytes, error, created_at`

func scanMapSource(row interface{ Scan(dest ...any) error }, m *model.MapSource) error {
	return row.Scan(&m.ID, &m.Name, &m.URL, &m.Version, &m.Active, &m.Country, &m.City, &m.Status, &m.File, &m.SizeBytes, &m.Error, &m.CreatedAt)
}

// ListSources returns every hosted map file, oldest first (admin console; no outlines).
func (r *PostgresMapCoverageRepository) ListSources(ctx context.Context) ([]model.MapSource, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+mapSourceColumns+` FROM map_sources ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list map sources: %w", err)
	}
	defer rows.Close()

	sources := []model.MapSource{}
	for rows.Next() {
		var m model.MapSource
		if err := scanMapSource(rows, &m); err != nil {
			return nil, fmt.Errorf("scan map source: %w", err)
		}
		sources = append(sources, m)
	}
	return sources, rows.Err()
}

// ListAppMaps returns the maps the app uses: turned on and ready, with their outlines.
func (r *PostgresMapCoverageRepository) ListAppMaps(ctx context.Context) ([]model.MapSource, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT name, url, version, area FROM map_sources WHERE active AND status = 'ready' ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list app maps: %w", err)
	}
	defer rows.Close()

	maps := []model.MapSource{}
	for rows.Next() {
		var m model.MapSource
		if err := rows.Scan(&m.Name, &m.URL, &m.Version, &m.Area); err != nil {
			return nil, fmt.Errorf("scan app map: %w", err)
		}
		maps = append(maps, m)
	}
	return maps, rows.Err()
}

// GetSource returns one hosted map file.
func (r *PostgresMapCoverageRepository) GetSource(ctx context.Context, id uuid.UUID) (*model.MapSource, error) {
	var m model.MapSource
	err := scanMapSource(r.pool.QueryRow(ctx, `SELECT `+mapSourceColumns+` FROM map_sources WHERE id = $1`, id), &m)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrMapSourceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get map source: %w", err)
	}
	return &m, nil
}

// CreateSource adds a map file hosted elsewhere (ready at once).
func (r *PostgresMapCoverageRepository) CreateSource(ctx context.Context, req model.SaveMapSourceRequest) (*model.MapSource, error) {
	var m model.MapSource
	err := scanMapSource(r.pool.QueryRow(ctx,
		`INSERT INTO map_sources (name, url, version, active) VALUES ($1, $2, $3, $4) RETURNING `+mapSourceColumns,
		req.Name, req.URL, req.Version, req.Active,
	), &m)
	if err != nil {
		return nil, fmt.Errorf("create map source: %w", err)
	}
	return &m, nil
}

// AddBuild adds a map the server is about to build (building or queued), off until enabled.
func (r *PostgresMapCoverageRepository) AddBuild(ctx context.Context, b model.NewMapBuild) (*model.MapSource, error) {
	var m model.MapSource
	err := scanMapSource(r.pool.QueryRow(ctx,
		`INSERT INTO map_sources (name, url, active, country, city, status, file) VALUES ($1, $2, false, $3, $4, $5, $6)
		 RETURNING `+mapSourceColumns,
		b.Name, b.URL, b.Country, b.City, b.Status, b.File,
	), &m)
	if err != nil {
		return nil, fmt.Errorf("start map build: %w", err)
	}
	return &m, nil
}

// MarkBuilding moves a queued map to building when its turn comes.
func (r *PostgresMapCoverageRepository) MarkBuilding(ctx context.Context, id uuid.UUID) error {
	if _, err := r.pool.Exec(ctx, `UPDATE map_sources SET status = 'building' WHERE id = $1`, id); err != nil {
		return fmt.Errorf("mark map building: %w", err)
	}
	return nil
}

// FinishBuild marks a built map ready, with its size and the outline the app uses.
func (r *PostgresMapCoverageRepository) FinishBuild(ctx context.Context, id uuid.UUID, sizeBytes int64, area []byte) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE map_sources SET status = 'ready', size_bytes = $1, area = $2, error = '' WHERE id = $3`,
		sizeBytes, area, id)
	if err != nil {
		return fmt.Errorf("finish map build: %w", err)
	}
	return nil
}

// FailBuild marks a build failed with the reason.
func (r *PostgresMapCoverageRepository) FailBuild(ctx context.Context, id uuid.UUID, reason string) error {
	_, err := r.pool.Exec(ctx, `UPDATE map_sources SET status = 'failed', error = $1 WHERE id = $2`, reason, id)
	if err != nil {
		return fmt.Errorf("fail map build: %w", err)
	}
	return nil
}

// FailInterruptedBuilds marks builds that were running or waiting when the server stopped as failed; it returns
// their files so the half-written ones can be removed.
func (r *PostgresMapCoverageRepository) FailInterruptedBuilds(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`UPDATE map_sources SET status = 'failed', error = 'Interrupted by a server restart; remove it and build again'
		 WHERE status IN ('building', 'queued') RETURNING file`)
	if err != nil {
		return nil, fmt.Errorf("fail interrupted map builds: %w", err)
	}
	defer rows.Close()
	var files []string
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			return nil, fmt.Errorf("scan interrupted build: %w", err)
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

// UpdateSource replaces a hosted map file's name, URL, version and on/off state.
func (r *PostgresMapCoverageRepository) UpdateSource(ctx context.Context, id uuid.UUID, req model.SaveMapSourceRequest) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE map_sources SET name = $1, url = $2, version = $3, active = $4 WHERE id = $5`,
		req.Name, req.URL, req.Version, req.Active, id,
	)
	if err != nil {
		return fmt.Errorf("update map source: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrMapSourceNotFound
	}
	return nil
}

// DeleteSource removes a hosted map file.
func (r *PostgresMapCoverageRepository) DeleteSource(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM map_sources WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete map source: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrMapSourceNotFound
	}
	return nil
}

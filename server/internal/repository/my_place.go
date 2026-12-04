package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

// nearPlaceMeters is how close to a person's place a new spot must be to notify them.
const nearPlaceMeters = 3000

type PostgresMyPlaceRepository struct {
	pool *pgxpool.Pool
}

func NewMyPlaceRepository(pool *pgxpool.Pool) *PostgresMyPlaceRepository {
	return &PostgresMyPlaceRepository{pool: pool}
}

func (r *PostgresMyPlaceRepository) List(ctx context.Context, personID uuid.UUID) ([]model.MyPlace, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, kind, ST_Y(location::geometry), ST_X(location::geometry), name, label
		 FROM my_places WHERE person_id = $1 ORDER BY created_at`, personID)
	if err != nil {
		return nil, fmt.Errorf("list places: %w", err)
	}
	defer rows.Close()

	places := []model.MyPlace{}
	for rows.Next() {
		var p model.MyPlace
		if err := rows.Scan(&p.ID, &p.Kind, &p.Lat, &p.Lng, &p.Name, &p.Label); err != nil {
			return nil, fmt.Errorf("scan place: %w", err)
		}
		places = append(places, p)
	}
	return places, rows.Err()
}

// Save adds a place. Home and work replace the one the person had; favourites add up.
func (r *PostgresMyPlaceRepository) Save(ctx context.Context, personID uuid.UUID, p model.MyPlace) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO my_places (person_id, kind, location, name)
		 VALUES ($1, $2, ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography, $5)
		 ON CONFLICT (person_id, kind) WHERE kind IN ('home', 'work') DO UPDATE SET location = EXCLUDED.location, name = EXCLUDED.name`,
		personID, p.Kind, p.Lng, p.Lat, p.Name)
	if err != nil {
		return fmt.Errorf("save place: %w", err)
	}
	return nil
}

func (r *PostgresMyPlaceRepository) Delete(ctx context.Context, personID, id uuid.UUID) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM my_places WHERE person_id = $1 AND id = $2`, personID, id); err != nil {
		return fmt.Errorf("delete place: %w", err)
	}
	return nil
}

// Rename sets the name of one of the person's places.
func (r *PostgresMyPlaceRepository) Rename(ctx context.Context, personID, id uuid.UUID, label string) error {
	if _, err := r.pool.Exec(ctx, `UPDATE my_places SET label = $3 WHERE person_id = $1 AND id = $2`, personID, id, label); err != nil {
		return fmt.Errorf("rename place: %w", err)
	}
	return nil
}

// PeopleNear returns who has a place within 3 km of the point, each with their nearest such place.
// With matchInterests, only people with an interest among the categories, and people who chose none.
func (r *PostgresMyPlaceRepository) PeopleNear(ctx context.Context, lat, lng float64, categories []string, matchInterests bool) ([]model.PersonNearPlace, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT ON (mp.person_id) mp.person_id, mp.kind, mp.label,
		        ST_Distance(mp.location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography)
		 FROM my_places mp JOIN persons p ON p.id = mp.person_id
		 WHERE ST_DWithin(mp.location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3)
		   AND (NOT $5 OR CASE WHEN jsonb_typeof(p.interests) = 'array' AND p.interests <> '[]' THEN p.interests ?| $4 ELSE TRUE END)
		 ORDER BY mp.person_id, ST_Distance(mp.location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography)`,
		lng, lat, nearPlaceMeters, categories, matchInterests)
	if err != nil {
		return nil, fmt.Errorf("find people near: %w", err)
	}
	defer rows.Close()

	var people []model.PersonNearPlace
	for rows.Next() {
		var p model.PersonNearPlace
		if err := rows.Scan(&p.PersonID, &p.Kind, &p.Label, &p.Meters); err != nil {
			return nil, fmt.Errorf("scan person near: %w", err)
		}
		people = append(people, p)
	}
	return people, rows.Err()
}

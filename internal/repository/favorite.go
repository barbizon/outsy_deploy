package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

type PostgresFavoriteRepository struct {
	pool *pgxpool.Pool
}

func NewFavoriteRepository(pool *pgxpool.Pool) *PostgresFavoriteRepository {
	return &PostgresFavoriteRepository{pool: pool}
}

func (r *PostgresFavoriteRepository) Add(ctx context.Context, req model.AddFavoriteRequest) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.pool.QueryRow(ctx,
		`INSERT INTO favorites (person_id, spot_id)
		 VALUES ($1, $2)
		 ON CONFLICT (person_id, spot_id) DO UPDATE SET person_id = favorites.person_id
		 RETURNING id`,
		req.PersonID, req.SpotID,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert favorite: %w", err)
	}
	return id, nil
}

func (r *PostgresFavoriteRepository) Remove(ctx context.Context, personID, spotID uuid.UUID) error {
	ct, err := r.pool.Exec(ctx,
		`DELETE FROM favorites WHERE person_id = $1 AND spot_id = $2`,
		personID, spotID,
	)
	if err != nil {
		return fmt.Errorf("delete favorite: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("favorite not found")
	}
	return nil
}

func (r *PostgresFavoriteRepository) List(ctx context.Context, filter model.FavoriteFilter) ([]model.FavoriteItem, int, error) {
	where := "1=1"
	args := []any{}
	argIdx := 1

	if filter.PersonID != nil {
		where += fmt.Sprintf(" AND f.person_id = $%d", argIdx)
		args = append(args, *filter.PersonID)
		argIdx++
	}

	var total int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM favorites f WHERE %s`, where)
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count favorites: %w", err)
	}

	query := fmt.Sprintf(
		`SELECT f.id, f.person_id, f.spot_id, t.title, t.name, t.phone, t.active,
		        ST_Y(t.location::geometry), ST_X(t.location::geometry), t.photo_url,
		        COALESCE(p.photo_url, '') as spot_owner_photo_url, f.created_at
		 FROM favorites f
		 JOIN spots t ON t.id = f.spot_id
		 LEFT JOIN persons p ON t.owner_id = p.id
		 WHERE %s
		 ORDER BY f.created_at DESC
		 LIMIT $%d OFFSET $%d`,
		where, argIdx, argIdx+1,
	)
	args = append(args, filter.GetPageSize(), filter.GetOffset())

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query favorites: %w", err)
	}
	defer rows.Close()

	var favorites []model.FavoriteItem
	for rows.Next() {
		var item model.FavoriteItem
		if err := rows.Scan(
			&item.ID, &item.PersonID, &item.SpotID,
			&item.SpotTitle, &item.SpotName, &item.SpotPhone,
			&item.SpotActive, &item.SpotLat, &item.SpotLng,
			&item.SpotPhotoURL, &item.SpotOwnerPhotoURL, &item.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan favorite: %w", err)
		}
		favorites = append(favorites, item)
	}
	return favorites, total, rows.Err()
}

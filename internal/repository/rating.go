package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

type PostgresRatingRepository struct {
	pool *pgxpool.Pool
}

func NewRatingRepository(pool *pgxpool.Pool) *PostgresRatingRepository {
	return &PostgresRatingRepository{pool: pool}
}

func (r *PostgresRatingRepository) Create(ctx context.Context, req model.CreateRatingRequest) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.pool.QueryRow(ctx,
		`INSERT INTO ratings (person_id, spot_id, score, comment)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (person_id, spot_id)
		 DO UPDATE SET score = EXCLUDED.score, comment = EXCLUDED.comment, created_at = NOW()
		 RETURNING id`,
		req.PersonID, req.SpotID, req.Score, req.Comment,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert rating: %w", err)
	}
	return id, nil
}

func (r *PostgresRatingRepository) Delete(ctx context.Context, id uuid.UUID, ownerID *uuid.UUID) error {
	query := `DELETE FROM ratings WHERE id = $1`
	args := []any{id}
	if ownerID != nil {
		query += ` AND person_id = $2`
		args = append(args, *ownerID)
	}
	ct, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("delete rating: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("rating not found")
	}
	return nil
}

func (r *PostgresRatingRepository) List(ctx context.Context, filter model.RatingFilter) ([]model.RatingListItem, int, error) {
	where := "1=1"
	args := []any{}
	argIdx := 1

	if filter.PersonID != nil {
		where += fmt.Sprintf(" AND r.person_id = $%d", argIdx)
		args = append(args, *filter.PersonID)
		argIdx++
	}
	if filter.SpotID != nil {
		where += fmt.Sprintf(" AND r.spot_id = $%d", argIdx)
		args = append(args, *filter.SpotID)
		argIdx++
	}

	var total int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM ratings r WHERE %s`, where)
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count ratings: %w", err)
	}

	query := fmt.Sprintf(
		`SELECT r.id, r.person_id, c.name, r.spot_id, t.title, t.name, r.score, r.comment, r.created_at
		 FROM ratings r
		 JOIN persons c ON c.id = r.person_id
		 JOIN spots t ON t.id = r.spot_id
		 WHERE %s
		 ORDER BY r.created_at DESC
		 LIMIT $%d OFFSET $%d`,
		where, argIdx, argIdx+1,
	)
	args = append(args, filter.GetPageSize(), filter.GetOffset())

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query ratings: %w", err)
	}
	defer rows.Close()

	var ratings []model.RatingListItem
	for rows.Next() {
		var item model.RatingListItem
		if err := rows.Scan(
			&item.ID, &item.PersonID, &item.PersonName,
			&item.SpotID, &item.SpotTitle, &item.SpotName,
			&item.Score, &item.Comment, &item.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan rating: %w", err)
		}
		ratings = append(ratings, item)
	}
	return ratings, total, rows.Err()
}

func (r *PostgresRatingRepository) GetSpotSummary(ctx context.Context, spotID uuid.UUID) (*model.SpotRatingSummary, error) {
	var summary model.SpotRatingSummary
	summary.SpotID = spotID
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(AVG(score)::float, 0), COUNT(*)
		 FROM ratings
		 WHERE spot_id = $1`,
		spotID,
	).Scan(&summary.AvgScore, &summary.TotalCount)
	if err != nil {
		return nil, fmt.Errorf("get spot rating summary: %w", err)
	}
	return &summary, nil
}

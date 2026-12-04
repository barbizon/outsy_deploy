package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

type PostgresFeedbackRepository struct {
	pool *pgxpool.Pool
}

func NewFeedbackRepository(pool *pgxpool.Pool) *PostgresFeedbackRepository {
	return &PostgresFeedbackRepository{pool: pool}
}

func (r *PostgresFeedbackRepository) Create(ctx context.Context, userID uuid.UUID, req model.CreateFeedbackRequest) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.pool.QueryRow(ctx,
		`INSERT INTO user_feedback (user_id, subject, message) VALUES ($1, $2, $3) RETURNING id`,
		userID, req.Subject, req.Message,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("create feedback: %w", err)
	}
	return id, nil
}

func (r *PostgresFeedbackRepository) List(ctx context.Context, page, pageSize int) (*model.PaginatedFeedback, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var total int
	err := r.pool.QueryRow(ctx, `SELECT count(*) FROM user_feedback`).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("count feedback: %w", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT f.id, f.user_id, COALESCE(p.name, 'Unknown') as user_name, COALESCE(p.email, '') as user_email, COALESCE(p.phone, '') as user_phone, f.subject, f.message, f.created_at
		 FROM user_feedback f
		 LEFT JOIN persons p ON f.user_id = p.id
		 ORDER BY f.created_at DESC
		 LIMIT $1 OFFSET $2`,
		pageSize, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("list feedback query: %w", err)
	}
	defer rows.Close()

	feedbacks := make([]model.FeedbackListItem, 0)
	for rows.Next() {
		var f model.FeedbackListItem
		err := rows.Scan(&f.ID, &f.UserID, &f.UserName, &f.UserEmail, &f.UserPhone, &f.Subject, &f.Message, &f.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("scan feedback: %w", err)
		}
		feedbacks = append(feedbacks, f)
	}

	return &model.PaginatedFeedback{
		Feedbacks: feedbacks,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}, nil
}

func (r *PostgresFeedbackRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM user_feedback WHERE id = $1`, id)
	return err
}

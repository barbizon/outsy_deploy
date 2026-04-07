package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

type PostgresAdminUserRepository struct {
	pool *pgxpool.Pool
}

func NewAdminUserRepository(pool *pgxpool.Pool) *PostgresAdminUserRepository {
	return &PostgresAdminUserRepository{pool: pool}
}

func (r *PostgresAdminUserRepository) FindByEmail(ctx context.Context, email string) (*model.AdminUser, string, error) {
	var user model.AdminUser
	var passwordHash string
	err := r.pool.QueryRow(ctx,
		`SELECT id, email, name, password_hash, created_at FROM admin_users WHERE email = $1`,
		email,
	).Scan(&user.ID, &user.Email, &user.Name, &passwordHash, &user.CreatedAt)
	if err != nil {
		return nil, "", fmt.Errorf("find admin user: %w", err)
	}
	return &user, passwordHash, nil
}

func (r *PostgresAdminUserRepository) CreateSession(ctx context.Context, userID string, token string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO sessions (id, user_id, expires_at) VALUES ($1, $2, $3)`,
		token, userID, expiresAt,
	)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

func (r *PostgresAdminUserRepository) FindSession(ctx context.Context, token string) (*model.AdminUser, error) {
	var user model.AdminUser
	err := r.pool.QueryRow(ctx,
		`SELECT u.id, u.email, u.name, u.created_at
		 FROM sessions s
		 JOIN admin_users u ON u.id = s.user_id
		 WHERE s.id = $1 AND s.expires_at > NOW()`,
		token,
	).Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find session: %w", err)
	}
	return &user, nil
}

func (r *PostgresAdminUserRepository) DeleteSession(ctx context.Context, token string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, token)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (r *PostgresAdminUserRepository) CleanExpiredSessions(ctx context.Context) (int64, error) {
	tag, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at < NOW()`)
	if err != nil {
		return 0, fmt.Errorf("clean expired sessions: %w", err)
	}
	return tag.RowsAffected(), nil
}

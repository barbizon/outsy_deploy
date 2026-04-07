package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresAppTokenRepository struct {
	pool *pgxpool.Pool
}

func NewAppTokenRepository(pool *pgxpool.Pool) *PostgresAppTokenRepository {
	return &PostgresAppTokenRepository{pool: pool}
}

func (r *PostgresAppTokenRepository) SetVerifyCode(ctx context.Context, entityType string, entityID uuid.UUID, codeHash string, expiresAt time.Time) error {
	table := entityType + "s" // "spot" → "spots", "person" → "persons"
	query := fmt.Sprintf(
		`UPDATE %s SET verify_code_hash = $1, verify_code_expires = $2 WHERE id = $3`,
		table,
	)
	tag, err := r.pool.Exec(ctx, query, codeHash, expiresAt, entityID)
	if err != nil {
		return fmt.Errorf("set verify code: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("entity not found: %s/%s", entityType, entityID)
	}
	return nil
}

func (r *PostgresAppTokenRepository) GetVerifyCode(ctx context.Context, entityType string, entityID uuid.UUID) (string, time.Time, error) {
	table := entityType + "s"
	query := fmt.Sprintf(
		`SELECT verify_code_hash, verify_code_expires FROM %s WHERE id = $1`,
		table,
	)
	var hash *string
	var expiresAt *time.Time
	err := r.pool.QueryRow(ctx, query, entityID).Scan(&hash, &expiresAt)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("get verify code: %w", err)
	}
	if hash == nil || expiresAt == nil {
		return "", time.Time{}, fmt.Errorf("no verify code set")
	}
	return *hash, *expiresAt, nil
}

func (r *PostgresAppTokenRepository) ClearVerifyCode(ctx context.Context, entityType string, entityID uuid.UUID) error {
	table := entityType + "s"
	query := fmt.Sprintf(
		`UPDATE %s SET verify_code_hash = NULL, verify_code_expires = NULL WHERE id = $1`,
		table,
	)
	_, err := r.pool.Exec(ctx, query, entityID)
	if err != nil {
		return fmt.Errorf("clear verify code: %w", err)
	}
	return nil
}

func (r *PostgresAppTokenRepository) CreateAppToken(ctx context.Context, token, entityType string, entityID uuid.UUID) error {
	// Revoke any existing tokens for this entity before issuing a new one (SEC-13)
	_, _ = r.pool.Exec(ctx,
		`DELETE FROM app_tokens WHERE entity_type = $1 AND entity_id = $2`,
		entityType, entityID,
	)

	_, err := r.pool.Exec(ctx,
		`INSERT INTO app_tokens (token, entity_type, entity_id) VALUES ($1, $2, $3)`,
		token, entityType, entityID,
	)
	if err != nil {
		return fmt.Errorf("create app token: %w", err)
	}
	return nil
}

func (r *PostgresAppTokenRepository) FindByAppToken(ctx context.Context, token string) (string, uuid.UUID, error) {
	var entityType string
	var entityID uuid.UUID
	err := r.pool.QueryRow(ctx,
		`SELECT entity_type, entity_id FROM app_tokens WHERE token = $1`,
		token,
	).Scan(&entityType, &entityID)
	if err != nil {
		return "", uuid.Nil, fmt.Errorf("find by app token: %w", err)
	}
	return entityType, entityID, nil
}

func (r *PostgresAppTokenRepository) DeleteAppToken(ctx context.Context, token string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM app_tokens WHERE token = $1`, token)
	if err != nil {
		return fmt.Errorf("delete app token: %w", err)
	}
	return nil
}

func (r *PostgresAppTokenRepository) ActivateSpot(ctx context.Context, spotID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE spots SET active = true, updated_at = NOW() WHERE id = $1 AND active = false`,
		spotID,
	)
	if err != nil {
		return fmt.Errorf("activate spot: %w", err)
	}
	return nil
}

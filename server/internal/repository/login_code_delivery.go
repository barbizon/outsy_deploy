package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

type PostgresLoginCodeDeliveryRepository struct {
	pool *pgxpool.Pool
}

func NewLoginCodeDeliveryRepository(pool *pgxpool.Pool) *PostgresLoginCodeDeliveryRepository {
	return &PostgresLoginCodeDeliveryRepository{pool: pool}
}

func (r *PostgresLoginCodeDeliveryRepository) Get(ctx context.Context) (model.LoginCodeDelivery, error) {
	var d model.LoginCodeDelivery
	err := r.pool.QueryRow(ctx, `SELECT method, script_url, script_key FROM login_code_delivery`).Scan(&d.Method, &d.ScriptURL, &d.ScriptKey)
	if err != nil {
		return d, fmt.Errorf("read login code delivery: %w", err)
	}
	return d, nil
}

func (r *PostgresLoginCodeDeliveryRepository) Save(ctx context.Context, d model.LoginCodeDelivery) error {
	_, err := r.pool.Exec(ctx, `UPDATE login_code_delivery SET method = $1, script_url = $2, script_key = $3`, d.Method, d.ScriptURL, d.ScriptKey)
	if err != nil {
		return fmt.Errorf("save login code delivery: %w", err)
	}
	return nil
}

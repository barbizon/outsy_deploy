package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

type PostgresNotificationLimitsRepository struct {
	pool *pgxpool.Pool
}

func NewNotificationLimitsRepository(pool *pgxpool.Pool) *PostgresNotificationLimitsRepository {
	return &PostgresNotificationLimitsRepository{pool: pool}
}

func (r *PostgresNotificationLimitsRepository) Get(ctx context.Context) (model.NotificationLimits, error) {
	var l model.NotificationLimits
	err := r.pool.QueryRow(ctx,
		`SELECT invite_quiet_minutes, new_spot_daily, near_place_daily, pulse_quiet_minutes, change_quiet_minutes, near_match_interests FROM notification_limits`,
	).Scan(&l.InviteQuietMinutes, &l.NewSpotDaily, &l.NearPlaceDaily, &l.PulseQuietMinutes, &l.ChangeQuietMinutes, &l.NearMatchInterests)
	if err != nil {
		return l, fmt.Errorf("read notification limits: %w", err)
	}
	return l, nil
}

func (r *PostgresNotificationLimitsRepository) Save(ctx context.Context, l model.NotificationLimits) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE notification_limits SET invite_quiet_minutes = $1, new_spot_daily = $2, near_place_daily = $3, pulse_quiet_minutes = $4, near_match_interests = $5, change_quiet_minutes = $6`,
		l.InviteQuietMinutes, l.NewSpotDaily, l.NearPlaceDaily, l.PulseQuietMinutes, l.NearMatchInterests, l.ChangeQuietMinutes)
	if err != nil {
		return fmt.Errorf("save notification limits: %w", err)
	}
	return nil
}

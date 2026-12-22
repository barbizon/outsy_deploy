package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/push"
)

type PostgresPushTokenRepository struct {
	pool *pgxpool.Pool
}

func NewPushTokenRepository(pool *pgxpool.Pool) *PostgresPushTokenRepository {
	return &PostgresPushTokenRepository{pool: pool}
}

// Save registers a phone for a person; a phone already known moves to this person.
func (r *PostgresPushTokenRepository) Save(ctx context.Context, personID uuid.UUID, token, lang, tz, channel string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO push_tokens (token, person_id, lang, tz, channel) VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (token) DO UPDATE SET person_id = EXCLUDED.person_id, lang = EXCLUDED.lang, tz = EXCLUDED.tz, channel = EXCLUDED.channel, updated_at = NOW()`,
		token, personID, lang, tz, channel)
	if err != nil {
		return fmt.Errorf("save push token: %w", err)
	}
	return nil
}

func (r *PostgresPushTokenRepository) Delete(ctx context.Context, token string) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM push_tokens WHERE token = $1`, token); err != nil {
		return fmt.Errorf("delete push token: %w", err)
	}
	return nil
}

// PhonesFor returns the person's phones, or none when the person turned this kind off.
func (r *PostgresPushTokenRepository) PhonesFor(ctx context.Context, personID uuid.UUID, kind string) ([]push.Phone, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT t.token, t.lang, t.tz, t.channel FROM push_tokens t JOIN persons p ON p.id = t.person_id
		 WHERE t.person_id = $1 AND NOT ($2 = ANY(p.push_off))`, personID, kind)
	if err != nil {
		return nil, fmt.Errorf("list push tokens: %w", err)
	}
	defer rows.Close()

	var phones []push.Phone
	for rows.Next() {
		var p push.Phone
		if err := rows.Scan(&p.Token, &p.Lang, &p.TZ, &p.Channel); err != nil {
			return nil, fmt.Errorf("scan push token: %w", err)
		}
		phones = append(phones, p)
	}
	return phones, rows.Err()
}

// KindsOff returns the notification kinds the person turned off.
func (r *PostgresPushTokenRepository) KindsOff(ctx context.Context, personID uuid.UUID) ([]string, error) {
	var off []string
	if err := r.pool.QueryRow(ctx, `SELECT push_off FROM persons WHERE id = $1`, personID).Scan(&off); err != nil {
		return nil, fmt.Errorf("read push settings: %w", err)
	}
	return off, nil
}

// SetKind turns one notification kind on or off for the person.
func (r *PostgresPushTokenRepository) SetKind(ctx context.Context, personID uuid.UUID, kind string, on bool) error {
	q := `UPDATE persons SET push_off = array_append(array_remove(push_off, $2), $2) WHERE id = $1`
	if on {
		q = `UPDATE persons SET push_off = array_remove(push_off, $2) WHERE id = $1`
	}
	if _, err := r.pool.Exec(ctx, q, personID, kind); err != nil {
		return fmt.Errorf("save push setting: %w", err)
	}
	return nil
}

// PeopleGoing returns everyone with a live pulse on the spot; with comingOnly, without those who
// only tapped Maybe (pulse type 1).
func (r *PostgresPushTokenRepository) PeopleGoing(ctx context.Context, spotID uuid.UUID, comingOnly bool) ([]uuid.UUID, error) {
	q := `SELECT DISTINCT person_id FROM signals WHERE spot_id = $1 AND active AND expires_at > NOW()`
	if comingOnly {
		q += ` AND pulse_type > 1`
	}
	return r.people(ctx, q, spotID)
}

// CircleMembers returns the members of the circles.
func (r *PostgresPushTokenRepository) CircleMembers(ctx context.Context, circleIDs []uuid.UUID) ([]uuid.UUID, error) {
	return r.people(ctx, `SELECT DISTINCT person_id FROM circle_members WHERE circle_id = ANY($1)`, circleIDs)
}

func (r *PostgresPushTokenRepository) people(ctx context.Context, query string, arg any) ([]uuid.UUID, error) {
	rows, err := r.pool.Query(ctx, query, arg)
	if err != nil {
		return nil, fmt.Errorf("list people to notify: %w", err)
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan person: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

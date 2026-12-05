package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

// blockedBetween is the SQL test "one of these two people blocked the other"; %[1]s and %[2]s are the two people.
const blockedBetween = `EXISTS (SELECT 1 FROM blocks b WHERE (b.blocker_id = %[1]s AND b.blocked_id = %[2]s) OR (b.blocker_id = %[2]s AND b.blocked_id = %[1]s))`

type PostgresBlockRepository struct {
	pool *pgxpool.Pool
}

func NewBlockRepository(pool *pgxpool.Pool) *PostgresBlockRepository {
	return &PostgresBlockRepository{pool: pool}
}

// Block records the block and parts the two people: each leaves the other's circles,
// and their live pulses on each other's spots end.
func (r *PostgresBlockRepository) Block(ctx context.Context, blockerID, blockedID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin block: %w", err)
	}
	defer tx.Rollback(ctx)
	for _, q := range []string{
		`INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		`DELETE FROM circle_members cm USING circles c
		 WHERE c.id = cm.circle_id AND ((c.owner_id = $1 AND cm.person_id = $2) OR (c.owner_id = $2 AND cm.person_id = $1))`,
		`UPDATE signals g SET active = false FROM spots s
		 WHERE s.id = g.spot_id AND g.active AND ((s.owner_id = $1 AND g.person_id = $2) OR (s.owner_id = $2 AND g.person_id = $1))`,
	} {
		if _, err := tx.Exec(ctx, q, blockerID, blockedID); err != nil {
			return fmt.Errorf("block person: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func (r *PostgresBlockRepository) Unblock(ctx context.Context, blockerID, blockedID uuid.UUID) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, blockerID, blockedID); err != nil {
		return fmt.Errorf("unblock person: %w", err)
	}
	return nil
}

// List returns the people this person blocked, newest first.
func (r *PostgresBlockRepository) List(ctx context.Context, blockerID uuid.UUID) ([]model.BlockedPerson, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT p.id, p.name, COALESCE(p.photo_url, ''), b.created_at
		 FROM blocks b JOIN persons p ON p.id = b.blocked_id
		 WHERE b.blocker_id = $1 ORDER BY b.created_at DESC`, blockerID)
	if err != nil {
		return nil, fmt.Errorf("list blocked people: %w", err)
	}
	defer rows.Close()
	people := []model.BlockedPerson{}
	for rows.Next() {
		var p model.BlockedPerson
		if err := rows.Scan(&p.PersonID, &p.Name, &p.PhotoURL, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan blocked person: %w", err)
		}
		people = append(people, p)
	}
	return people, rows.Err()
}

// Between is true when either of the two blocked the other.
func (r *PostgresBlockRepository) Between(ctx context.Context, a, b uuid.UUID) (bool, error) {
	var blocked bool
	if err := r.pool.QueryRow(ctx, `SELECT `+fmt.Sprintf(blockedBetween, "$1", "$2"), a, b).Scan(&blocked); err != nil {
		return false, fmt.Errorf("check block: %w", err)
	}
	return blocked, nil
}

// PartedFrom returns everyone this person blocked or was blocked by.
func (r *PostgresBlockRepository) PartedFrom(ctx context.Context, personID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT blocked_id FROM blocks WHERE blocker_id = $1 UNION SELECT blocker_id FROM blocks WHERE blocked_id = $1`, personID)
	if err != nil {
		return nil, fmt.Errorf("list parted people: %w", err)
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan parted person: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

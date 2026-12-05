package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

type PostgresCircleRepository struct {
	pool *pgxpool.Pool
}

func NewCircleRepository(pool *pgxpool.Pool) *PostgresCircleRepository {
	return &PostgresCircleRepository{pool: pool}
}

func (r *PostgresCircleRepository) Create(ctx context.Context, ownerID uuid.UUID, req model.CreateCircleRequest) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.pool.QueryRow(ctx,
		`INSERT INTO circles (owner_id, name, description) VALUES ($1, $2, $3) RETURNING id`,
		ownerID, req.Name, req.Description,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("create circle: %w", err)
	}
	return id, nil
}

func (r *PostgresCircleRepository) Update(ctx context.Context, id uuid.UUID, ownerID uuid.UUID, req model.UpdateCircleRequest) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE circles SET name = $1, description = $2 WHERE id = $3 AND owner_id = $4`,
		req.Name, req.Description, id, ownerID,
	)
	if err != nil {
		return fmt.Errorf("update circle: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("circle not found or unauthorized")
	}
	return nil
}

func (r *PostgresCircleRepository) Delete(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM circles WHERE id = $1 AND owner_id = $2`,
		id, ownerID,
	)
	if err != nil {
		return fmt.Errorf("delete circle: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("circle not found or unauthorized")
	}
	return nil
}

func (r *PostgresCircleRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Circle, error) {
	var c model.Circle
	err := r.pool.QueryRow(ctx,
		`SELECT id, owner_id, name, description, join_code, created_at FROM circles WHERE id = $1`,
		id,
	).Scan(&c.ID, &c.OwnerID, &c.Name, &c.Description, &c.JoinCode, &c.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find circle: %w", err)
	}
	return &c, nil
}

func (r *PostgresCircleRepository) ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]model.Circle, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, owner_id, name, description, join_code, created_at FROM circles WHERE owner_id = $1 ORDER BY created_at DESC`,
		ownerID,
	)
	if err != nil {
		return nil, fmt.Errorf("list circles: %w", err)
	}
	defer rows.Close()

	var circles []model.Circle
	for rows.Next() {
		var c model.Circle
		if err := rows.Scan(&c.ID, &c.OwnerID, &c.Name, &c.Description, &c.JoinCode, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan circle: %w", err)
		}
		circles = append(circles, c)
	}
	return circles, rows.Err()
}

func (r *PostgresCircleRepository) AddMember(ctx context.Context, circleID, personID uuid.UUID, ownerID uuid.UUID) error {
	// Verify ownership first
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM circles WHERE id = $1 AND owner_id = $2)`, circleID, ownerID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("verify circle ownership: %w", err)
	}
	if !exists {
		return fmt.Errorf("circle not found or unauthorized")
	}

	_, err = r.pool.Exec(ctx,
		`INSERT INTO circle_members (circle_id, person_id) SELECT $1, $2 WHERE NOT `+fmt.Sprintf(blockedBetween, "$2", "$3")+` ON CONFLICT DO NOTHING`,
		circleID, personID, ownerID,
	)
	if err != nil {
		return fmt.Errorf("add circle member: %w", err)
	}
	return nil
}

// JoinByCode adds the person to the circle with this code. Nil when no one else's circle has it.
func (r *PostgresCircleRepository) JoinByCode(ctx context.Context, code string, personID uuid.UUID) (*model.JoinedCircle, error) {
	var j model.JoinedCircle
	err := r.pool.QueryRow(ctx,
		`WITH c AS (
		     SELECT c.id, c.name, p.name AS owner
		     FROM circles c JOIN persons p ON p.id = c.owner_id
		     WHERE c.join_code = upper(trim($1)) AND c.owner_id <> $2 AND NOT `+fmt.Sprintf(blockedBetween, "c.owner_id", "$2")+`
		 ), added AS (
		     INSERT INTO circle_members (circle_id, person_id) SELECT id, $2 FROM c ON CONFLICT DO NOTHING
		 )
		 SELECT name, owner FROM c`,
		code, personID,
	).Scan(&j.CircleName, &j.OwnerName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("join circle: %w", err)
	}
	return &j, nil
}

func (r *PostgresCircleRepository) RemoveMember(ctx context.Context, circleID, personID uuid.UUID, ownerID uuid.UUID) error {
	// Verify ownership first
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM circles WHERE id = $1 AND owner_id = $2)`, circleID, ownerID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("verify circle ownership: %w", err)
	}
	if !exists {
		return fmt.Errorf("circle not found or unauthorized")
	}

	_, err = r.pool.Exec(ctx,
		`DELETE FROM circle_members WHERE circle_id = $1 AND person_id = $2`,
		circleID, personID,
	)
	if err != nil {
		return fmt.Errorf("remove circle member: %w", err)
	}
	return nil
}

func (r *PostgresCircleRepository) ListMembers(ctx context.Context, circleID uuid.UUID) ([]model.CircleMemberListItem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT p.id,
		        CASE WHEN p.name = p.phone THEN 'User ' || LEFT(p.phone, 3) || '***' ELSE p.name END,
		        p.photo_url, cm.created_at
		 FROM circle_members cm
		 JOIN persons p ON cm.person_id = p.id
		 WHERE cm.circle_id = $1
		 ORDER BY p.name ASC`,
		circleID,
	)
	if err != nil {
		return nil, fmt.Errorf("list circle members: %w", err)
	}
	defer rows.Close()

	var members []model.CircleMemberListItem
	for rows.Next() {
		var m model.CircleMemberListItem
		if err := rows.Scan(&m.PersonID, &m.Name, &m.PhotoURL, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan circle member: %w", err)
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (r *PostgresCircleRepository) GetCirclesForSpot(ctx context.Context, spotID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.pool.Query(ctx, `SELECT circle_id FROM spot_circles WHERE spot_id = $1`, spotID)
	if err != nil {
		return nil, fmt.Errorf("get circles for spot: %w", err)
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan circle id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *PostgresCircleRepository) ListCirclesWithMember(ctx context.Context, ownerID, personID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT c.id 
		 FROM circles c
		 JOIN circle_members cm ON c.id = cm.circle_id
		 WHERE c.owner_id = $1 AND cm.person_id = $2`,
		ownerID, personID,
	)
	if err != nil {
		return nil, fmt.Errorf("list circles with member: %w", err)
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan circle id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

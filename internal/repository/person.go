package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

type PostgresPersonRepository struct {
	pool *pgxpool.Pool
}

func NewPersonRepository(pool *pgxpool.Pool) *PostgresPersonRepository {
	return &PostgresPersonRepository{pool: pool}
}

func (r *PostgresPersonRepository) Create(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error) {
	phoneHash := model.HashPhone(req.Phone)
	phone := req.Phone
	hidePhone := req.HidePhone
	hideEmail := req.HideEmail
	if req.PhoneProtected {
		phone = ""
		hidePhone = true
	}

	var id uuid.UUID
	err := r.pool.QueryRow(ctx,
		`INSERT INTO persons (name, phone, phone_hash, email, phone_protected, hide_phone, hide_email) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		req.Name, phone, phoneHash, req.Email, req.PhoneProtected, hidePhone, hideEmail,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert person: %w", err)
	}
	return id, nil
}

func (r *PostgresPersonRepository) Update(ctx context.Context, id uuid.UUID, req model.UpdatePersonRequest) error {
	phone := req.Phone
	hidePhone := req.HidePhone

	if req.PhoneProtected && req.Phone == "" {
		// Already protected, no phone provided — keep existing hash, just update other fields
		tag, err := r.pool.Exec(ctx,
			`UPDATE persons SET name = $2, phone = '', email = $3, hide_phone = true, hide_email = $4, phone_protected = true WHERE id = $1`,
			id, req.Name, req.Email, req.HideEmail,
		)
		if err != nil {
			return fmt.Errorf("update person: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("person not found: %s", id)
		}
		return nil
	}

	phoneHash := model.HashPhone(req.Phone)
	if req.PhoneProtected {
		phone = ""
		hidePhone = true
	}

	tag, err := r.pool.Exec(ctx,
		`UPDATE persons SET name = $2, phone = $3, phone_hash = $4, email = $5, hide_phone = $6, hide_email = $7, phone_protected = $8 WHERE id = $1`,
		id, req.Name, phone, phoneHash, req.Email, hidePhone, req.HideEmail, req.PhoneProtected,
	)
	if err != nil {
		return fmt.Errorf("update person: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("person not found: %s", id)
	}
	return nil
}

func (r *PostgresPersonRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Person, error) {
	var c model.Person
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, phone, email, photo_url, locked, hide_phone, hide_email, phone_protected, created_at FROM persons WHERE id = $1`,
		id,
	).Scan(&c.ID, &c.Name, &c.Phone, &c.Email, &c.PhotoURL, &c.Locked, &c.HidePhone, &c.HideEmail, &c.PhoneProtected, &c.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find person: %w", err)
	}
	return &c, nil
}

func (r *PostgresPersonRepository) FindByPhoneHashAndEmail(ctx context.Context, phoneHash, email string) (*model.Person, error) {
	var c model.Person
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, phone, email, photo_url, locked, hide_phone, hide_email, phone_protected, created_at FROM persons WHERE phone_hash = $1 AND email = $2`,
		phoneHash, email,
	).Scan(&c.ID, &c.Name, &c.Phone, &c.Email, &c.PhotoURL, &c.Locked, &c.HidePhone, &c.HideEmail, &c.PhoneProtected, &c.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find person by phone hash and email: %w", err)
	}
	return &c, nil
}

func (r *PostgresPersonRepository) List(ctx context.Context, filter model.PersonFilter) ([]model.PersonListItem, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM persons`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count persons: %w", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, name, phone, email, photo_url, locked, hide_phone, hide_email, phone_protected, created_at
		 FROM persons
		 ORDER BY created_at DESC
		 LIMIT $1 OFFSET $2`,
		filter.GetPageSize(), filter.GetOffset(),
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list persons: %w", err)
	}
	defer rows.Close()

	var persons []model.PersonListItem
	for rows.Next() {
		var c model.PersonListItem
		if err := rows.Scan(&c.ID, &c.Name, &c.Phone, &c.Email, &c.PhotoURL, &c.Locked, &c.HidePhone, &c.HideEmail, &c.PhoneProtected, &c.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan person: %w", err)
		}
		persons = append(persons, c)
	}
	return persons, total, rows.Err()
}

func (r *PostgresPersonRepository) SetLocked(ctx context.Context, id uuid.UUID, locked bool) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE persons SET locked = $2 WHERE id = $1`,
		id, locked,
	)
	if err != nil {
		return fmt.Errorf("set person locked: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("person not found: %s", id)
	}
	return nil
}

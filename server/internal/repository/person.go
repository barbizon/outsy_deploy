package repository

import (
	"context"
	"encoding/json"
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
	normalized, err := model.NormalizePhone(req.Phone)
	if err != nil {
		return uuid.Nil, err
	}
	phoneHash := model.HashPhone(normalized)
	phone := normalized
	hidePhone := req.HidePhone
	hideEmail := req.HideEmail
	if req.PhoneProtected {
		phone = ""
		hidePhone = true
	}

	var id uuid.UUID
	err = r.pool.QueryRow(ctx,
		`INSERT INTO persons (name, phone, phone_hash, email, phone_protected, hide_phone, hide_email, interests, user_type) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 0) RETURNING id`,
		req.Name, phone, phoneHash, req.Email, req.PhoneProtected, hidePhone, hideEmail, req.Interests,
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
		if req.UserType != nil {
			tag, err := r.pool.Exec(ctx,
				`UPDATE persons SET name = $2, phone = '', email = $3, hide_phone = true, hide_email = $4, phone_protected = true, interests = $5, user_type = $6 WHERE id = $1`,
				id, req.Name, req.Email, req.HideEmail, req.Interests, *req.UserType,
			)
			if err != nil {
				return fmt.Errorf("update person: %w", err)
			}
			if tag.RowsAffected() == 0 {
				return fmt.Errorf("person not found: %s", id)
			}
		} else {
			tag, err := r.pool.Exec(ctx,
				`UPDATE persons SET name = $2, phone = '', email = $3, hide_phone = true, hide_email = $4, phone_protected = true, interests = $5 WHERE id = $1`,
				id, req.Name, req.Email, req.HideEmail, req.Interests,
			)
			if err != nil {
				return fmt.Errorf("update person: %w", err)
			}
			if tag.RowsAffected() == 0 {
				return fmt.Errorf("person not found: %s", id)
			}
		}
		return nil
	}

	normalized, err := model.NormalizePhone(req.Phone)
	if err != nil {
		return err
	}
	phoneHash := model.HashPhone(normalized)
	phone = normalized
	if req.PhoneProtected {
		phone = ""
		hidePhone = true
	}

	if req.UserType != nil {
		tag, err := r.pool.Exec(ctx,
			`UPDATE persons SET name = $2, phone = $3, phone_hash = $4, email = $5, hide_phone = $6, hide_email = $7, phone_protected = $8, interests = $9, user_type = $10 WHERE id = $1`,
			id, req.Name, phone, phoneHash, req.Email, hidePhone, req.HideEmail, req.PhoneProtected, req.Interests, *req.UserType,
		)
		if err != nil {
			return fmt.Errorf("update person: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("person not found: %s", id)
		}
	} else {
		tag, err := r.pool.Exec(ctx,
			`UPDATE persons SET name = $2, phone = $3, phone_hash = $4, email = $5, hide_phone = $6, hide_email = $7, phone_protected = $8, interests = $9 WHERE id = $1`,
			id, req.Name, phone, phoneHash, req.Email, hidePhone, req.HideEmail, req.PhoneProtected, req.Interests,
		)
		if err != nil {
			return fmt.Errorf("update person: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("person not found: %s", id)
		}
	}
	return nil
}

func (r *PostgresPersonRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Person, error) {
	var c model.Person
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, phone, email, photo_url, locked, hide_phone, hide_email, phone_protected, interests, user_type, created_at, pending_photo_url, adult_at IS NOT NULL, terms_version FROM persons WHERE id = $1`,
		id,
	).Scan(&c.ID, &c.Name, &c.Phone, &c.Email, &c.PhotoURL, &c.Locked, &c.HidePhone, &c.HideEmail, &c.PhoneProtected, &c.Interests, &c.UserType, &c.CreatedAt, &c.PendingPhotoURL, &c.Adult, &c.TermsVersion)
	if err != nil {
		return nil, fmt.Errorf("find person: %w", err)
	}
	return &c, nil
}

func (r *PostgresPersonRepository) FindByPhoneHash(ctx context.Context, phoneHash string) ([]model.Person, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, phone, email, photo_url, locked, hide_phone, hide_email, phone_protected, interests, user_type, created_at FROM persons WHERE phone_hash = $1 ORDER BY created_at`,
		phoneHash,
	)
	if err != nil {
		return nil, fmt.Errorf("find persons by phone hash: %w", err)
	}
	defer rows.Close()

	var persons []model.Person
	for rows.Next() {
		var c model.Person
		if err := rows.Scan(&c.ID, &c.Name, &c.Phone, &c.Email, &c.PhotoURL, &c.Locked, &c.HidePhone, &c.HideEmail, &c.PhoneProtected, &c.Interests, &c.UserType, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan person: %w", err)
		}
		persons = append(persons, c)
	}
	return persons, rows.Err()
}

func (r *PostgresPersonRepository) UpgradePhoneHash(ctx context.Context, id uuid.UUID, phone, phoneHash string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE persons SET phone_hash = $2, phone = CASE WHEN phone_protected THEN '' ELSE $3 END WHERE id = $1`,
		id, phoneHash, phone,
	)
	if err != nil {
		return fmt.Errorf("upgrade person phone hash: %w", err)
	}
	return nil
}

func (r *PostgresPersonRepository) List(ctx context.Context, filter model.PersonFilter) ([]model.PersonListItem, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM persons`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count persons: %w", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, name, phone, email, photo_url, locked, hide_phone, hide_email, phone_protected, interests, user_type, created_at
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
		if err := rows.Scan(&c.ID, &c.Name, &c.Phone, &c.Email, &c.PhotoURL, &c.Locked, &c.HidePhone, &c.HideEmail, &c.PhoneProtected, &c.Interests, &c.UserType, &c.CreatedAt); err != nil {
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

func (r *PostgresPersonRepository) GetUserTypes(ctx context.Context) ([]model.UserType, error) {
	rows, err := r.pool.Query(ctx, `
                SELECT t.id, t.name, COALESCE(t.description, ''), COALESCE(t.name_translated, '{}'),
                       COALESCE(t.description_translated, '{}'), t.created_at,
                       COALESCE(json_agg(json_build_object(
                           'id', bs.id, 'key', bs.key, 'name', bs.name,
                           'description', COALESCE(bs.description, ''),
                           'name_translated', COALESCE(bs.name_translated, '{}'),
                           'description_translated', COALESCE(bs.description_translated, '{}'),
                           'created_at', bs.created_at
                       )) FILTER (WHERE bs.id IS NOT NULL), '[]'::json)
                FROM user_types t
                LEFT JOIN user_type_services uts ON t.id = uts.user_type_id
                LEFT JOIN business_services bs ON uts.service_id = bs.id
                GROUP BY t.id
                ORDER BY t.id ASC
        `)
	if err != nil {
		return nil, fmt.Errorf("query user types: %w", err)
	}
	defer rows.Close()

	var types []model.UserType
	for rows.Next() {
		var ut model.UserType
		var servicesJSON []byte
		if err := rows.Scan(&ut.ID, &ut.Name, &ut.Description, &ut.NameTranslated, &ut.DescriptionTranslated, &ut.CreatedAt, &servicesJSON); err != nil {
			return nil, fmt.Errorf("scan user type: %w", err)
		}
		if err := json.Unmarshal(servicesJSON, &ut.Services); err != nil {
			return nil, fmt.Errorf("unmarshal services: %w", err)
		}
		for _, s := range ut.Services {
			ut.ServiceIDs = append(ut.ServiceIDs, s.ID)
		}
		types = append(types, ut)
	}
	return types, rows.Err()
}

func (r *PostgresPersonRepository) CreateUserType(ctx context.Context, req model.CreateUserTypeRequest) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO user_types (id, name, description, name_translated) VALUES ($1, $2, $3, $4)`,
		req.ID, req.Name, req.Description, req.NameTranslated,
	)
	if err != nil {
		return fmt.Errorf("insert user type: %w", err)
	}

	for _, serviceID := range req.ServiceIDs {
		_, err = tx.Exec(ctx,
			`INSERT INTO user_type_services (user_type_id, service_id) VALUES ($1, $2)`,
			req.ID, serviceID,
		)
		if err != nil {
			return fmt.Errorf("insert user type service: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *PostgresPersonRepository) UpdateUserType(ctx context.Context, id int, req model.UpdateUserTypeRequest) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx,
		`UPDATE user_types SET name = $2, description = $3, name_translated = $4, description_translated = $5 WHERE id = $1`,
		id, req.Name, req.Description, req.NameTranslated, req.DescriptionTranslated,
	)
	if err != nil {
		return fmt.Errorf("update user type: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user type not found: %d", id)
	}

	_, err = tx.Exec(ctx, `DELETE FROM user_type_services WHERE user_type_id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete user type services: %w", err)
	}

	for _, serviceID := range req.ServiceIDs {
		_, err = tx.Exec(ctx,
			`INSERT INTO user_type_services (user_type_id, service_id) VALUES ($1, $2)`,
			id, serviceID,
		)
		if err != nil {
			return fmt.Errorf("insert user type service: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *PostgresPersonRepository) ListBusinessServices(ctx context.Context) ([]model.BusinessService, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, key, name, COALESCE(description, ''), COALESCE(name_translated, '{}'), COALESCE(description_translated, '{}'), service_config, created_at FROM business_services ORDER BY name ASC`)
	if err != nil {
		return nil, fmt.Errorf("query business services: %w", err)
	}
	defer rows.Close()

	var services []model.BusinessService
	for rows.Next() {
		var s model.BusinessService
		if err := rows.Scan(&s.ID, &s.Key, &s.Name, &s.Description, &s.NameTranslated, &s.DescriptionTranslated, &s.ServiceConfig, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan business service: %w", err)
		}
		services = append(services, s)
	}
	return services, rows.Err()
}

func (r *PostgresPersonRepository) CreateBusinessService(ctx context.Context, req model.CreateBusinessServiceRequest) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx,
		`INSERT INTO business_services (key, name, description, name_translated, description_translated, service_config) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		req.Key, req.Name, req.Description, req.NameTranslated, req.DescriptionTranslated, req.ServiceConfig,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert business service: %w", err)
	}
	return id, nil
}

func (r *PostgresPersonRepository) UpdateBusinessService(ctx context.Context, id int, req model.UpdateBusinessServiceRequest) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE business_services SET key = $2, name = $3, description = $4, name_translated = $5, description_translated = $6, service_config = $7 WHERE id = $1`,
		id, req.Key, req.Name, req.Description, req.NameTranslated, req.DescriptionTranslated, req.ServiceConfig,
	)
	if err != nil {
		return fmt.Errorf("update business service: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("business service not found: %d", id)
	}
	return nil
}

func (r *PostgresPersonRepository) DeleteBusinessService(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM business_services WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete business service: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("business service not found: %d", id)
	}
	return nil
}

func (r *PostgresPersonRepository) ListUserServices(ctx context.Context, userID uuid.UUID) ([]model.UserService, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT us.user_id, us.service_id, bs.key, COALESCE(us.config, '{}'), us.created_at, us.updated_at 
		 FROM user_services us
		 JOIN business_services bs ON us.service_id = bs.id
		 WHERE us.user_id = $1`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("query user services: %w", err)
	}
	defer rows.Close()

	var result []model.UserService
	for rows.Next() {
		var us model.UserService
		if err := rows.Scan(&us.UserID, &us.ServiceID, &us.ServiceKey, &us.Config, &us.CreatedAt, &us.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan user service: %w", err)
		}
		result = append(result, us)
	}
	return result, rows.Err()
}

func (r *PostgresPersonRepository) UpsertUserService(ctx context.Context, userID uuid.UUID, serviceID int, req model.UpdateUserServiceRequest) error {
_, err := r.pool.Exec(ctx, "INSERT INTO user_services (user_id, service_id, config, updated_at) VALUES ($1, $2, $3, NOW()) ON CONFLICT (user_id, service_id) DO UPDATE SET config = $3, updated_at = NOW()", userID, serviceID, req.Config) 
if err != nil { 
		return fmt.Errorf("upsert user service: %w", err)
	}
	return nil
}

func (r *PostgresPersonRepository) ListUserServiceInstances(ctx context.Context, userID uuid.UUID) ([]model.UserServiceInstance, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT id, user_id, service_key, user_config, from_date, to_date, active, country, city, created_at, updated_at FROM user_service_instances WHERE user_id = $1 ORDER BY created_at DESC",
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("query user service instances: %w", err)
	}
	defer rows.Close()

	var result []model.UserServiceInstance
	for rows.Next() {
		var i model.UserServiceInstance
		if err := rows.Scan(&i.ID, &i.UserID, &i.ServiceKey, &i.UserConfig, &i.FromDate, &i.ToDate, &i.Active, &i.Country, &i.City, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan user service instance: %w", err)
		}
		result = append(result, i)
	}
	return result, rows.Err()
}

func (r *PostgresPersonRepository) GetUserServiceInstance(ctx context.Context, userID, instanceID uuid.UUID) (*model.UserServiceInstance, error) {
	var i model.UserServiceInstance
	err := r.pool.QueryRow(ctx,
		"SELECT id, user_id, service_key, user_config, from_date, to_date, active, country, city, created_at, updated_at FROM user_service_instances WHERE id = $1 AND user_id = $2",
		instanceID, userID,
	).Scan(&i.ID, &i.UserID, &i.ServiceKey, &i.UserConfig, &i.FromDate, &i.ToDate, &i.Active, &i.Country, &i.City, &i.CreatedAt, &i.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("get user service instance: %w", err)
	}
	return &i, nil
}

func (r *PostgresPersonRepository) CreateUserServiceInstance(ctx context.Context, userID uuid.UUID, req model.CreateUserServiceInstanceRequest) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.pool.QueryRow(ctx,
		"INSERT INTO user_service_instances (user_id, service_key, user_config, from_date, to_date, active, country, city) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id",
		userID, req.ServiceKey, req.UserConfig, req.FromDate, req.ToDate, req.Active, req.Country, req.City,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert user service instance: %w", err)
	}
	return id, nil
}

func (r *PostgresPersonRepository) UpdateUserServiceInstance(ctx context.Context, userID uuid.UUID, instanceID uuid.UUID, req model.UpdateUserServiceInstanceRequest) error {
	tag, err := r.pool.Exec(ctx,
		"UPDATE user_service_instances SET user_config = $3, from_date = $4, to_date = $5, active = $6, country = $7, city = $8, updated_at = NOW() WHERE id = $1 AND user_id = $2",
		instanceID, userID, req.UserConfig, req.FromDate, req.ToDate, req.Active, req.Country, req.City,
	)
	if err != nil {
		return fmt.Errorf("update user service instance: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("instance not found")
	}
	return nil
}

func (r *PostgresPersonRepository) DeleteUserServiceInstance(ctx context.Context, userID uuid.UUID, instanceID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM user_service_instances WHERE id = $1 AND user_id = $2", instanceID, userID)
	if err != nil {
		return fmt.Errorf("delete user service instance: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("instance not found")
	}
	return nil
}

// DeleteAccount removes a person and everything they created: their spots (with the pulses,
// ratings on them), their own pulses, ratings and login tokens.
// Circles, circle memberships and feedback go with the person row (ON DELETE CASCADE).
// It returns the photo URLs of the person and their spots, so the caller can delete the files.
func (r *PostgresPersonRepository) DeleteAccount(ctx context.Context, id uuid.UUID) ([]string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin delete account: %w", err)
	}
	defer tx.Rollback(ctx)

	var photos []string
	rows, err := tx.Query(ctx,
		`SELECT photo_url FROM persons WHERE id = $1 AND photo_url <> ''
		 UNION ALL
		 SELECT pending_photo_url FROM persons WHERE id = $1 AND pending_photo_url <> ''
		 UNION ALL
		 SELECT photo_url FROM spots WHERE owner_id = $1 AND photo_url <> ''
		 UNION ALL
		 SELECT pending_photo_url FROM spots WHERE owner_id = $1 AND pending_photo_url <> ''`, id)
	if err != nil {
		return nil, fmt.Errorf("list account photos: %w", err)
	}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan account photo: %w", err)
		}
		photos = append(photos, p)
	}
	rows.Close()

	owned := `(SELECT id FROM spots WHERE owner_id = $1)`
	stmts := []string{
		`DELETE FROM signals WHERE person_id = $1 OR spot_id IN ` + owned,
		`DELETE FROM signals_history WHERE person_id = $1 OR spot_id IN ` + owned,
		`DELETE FROM ratings WHERE person_id = $1 OR spot_id IN ` + owned,
		`DELETE FROM spots_history WHERE owner_id = $1`,
		`DELETE FROM spots WHERE owner_id = $1`,
		`DELETE FROM app_tokens WHERE entity_type = 'person' AND entity_id = $1`,
		`DELETE FROM persons WHERE id = $1`,
	}
	for _, q := range stmts {
		if _, err := tx.Exec(ctx, q, id); err != nil {
			return nil, fmt.Errorf("delete account: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit delete account: %w", err)
	}
	return photos, nil
}

// SetConsent records that the person confirmed being an adult and accepted this Terms version.
func (r *PostgresPersonRepository) SetConsent(ctx context.Context, id uuid.UUID, termsVersion int) error {
	if _, err := r.pool.Exec(ctx,
		`UPDATE persons SET adult_at = COALESCE(adult_at, NOW()), terms_version = $2, terms_at = NOW() WHERE id = $1`,
		id, termsVersion); err != nil {
		return fmt.Errorf("set consent: %w", err)
	}
	return nil
}

package db

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/model"
)

// BackfillPhones normalizes stored person phones to E.164 (updating phone and phone_hash)
// and drops the obsolete phone-only unique index. It is idempotent.
// Unparseable phones are left untouched. Phone-protected rows (phone = ”) are not touched.
func BackfillPhones(ctx context.Context, pool *pgxpool.Pool) error {
	rows, err := pool.Query(ctx, `SELECT id, phone, phone_hash FROM persons WHERE phone <> ''`)
	if err != nil {
		return fmt.Errorf("select persons for phone backfill: %w", err)
	}
	type change struct{ id, phone, hash string }
	var changes []change
	unparseable := 0
	for rows.Next() {
		var id, phone, hash string
		if err := rows.Scan(&id, &phone, &hash); err != nil {
			rows.Close()
			return fmt.Errorf("scan person for phone backfill: %w", err)
		}
		normalized, nerr := model.NormalizePhone(phone)
		if nerr != nil {
			unparseable++
			continue
		}
		if h := model.HashPhone(normalized); normalized != phone || h != hash {
			changes = append(changes, change{id, normalized, h})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate persons for phone backfill: %w", err)
	}

	updated := 0
	for _, c := range changes {
		if _, err := pool.Exec(ctx, `UPDATE persons SET phone = $2, phone_hash = $3 WHERE id = $1`, c.id, c.phone, c.hash); err != nil {
			// (phone_hash, email) collision: two accounts of the same person; leave it for manual cleanup.
			log.Printf("phone backfill: skipped one person: %v", err)
			continue
		}
		updated++
	}
	log.Printf("phone backfill: %d updated, %d unparseable left as is", updated, unparseable)

	// A person is identified by phone + email (idx_persons_unique_phone_hash_email); drop the
	// earlier phone-only unique index if a previous version created it.
	if _, err := pool.Exec(ctx, `DROP INDEX IF EXISTS idx_persons_unique_phone_hash`); err != nil {
		return fmt.Errorf("drop phone-only unique index: %w", err)
	}
	return nil
}

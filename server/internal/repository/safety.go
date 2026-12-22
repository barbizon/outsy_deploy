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

// SafetyRepository keeps reports, held spots, photos waiting for approval and the safety settings.
type SafetyRepository struct {
	pool *pgxpool.Pool
}

func NewSafetyRepository(pool *pgxpool.Pool) *SafetyRepository {
	return &SafetyRepository{pool: pool}
}

func (r *SafetyRepository) Settings(ctx context.Context) (model.SafetySettings, error) {
	var s model.SafetySettings
	err := r.pool.QueryRow(ctx, `SELECT refuse_words, review_words, hide_after, alert_email, require_terms FROM safety_settings`).
		Scan(&s.RefuseWords, &s.ReviewWords, &s.HideAfter, &s.AlertEmail, &s.RequireTerms)
	if err != nil {
		return s, fmt.Errorf("read safety settings: %w", err)
	}
	return s, nil
}

func (r *SafetyRepository) SaveSettings(ctx context.Context, s model.SafetySettings) error {
	_, err := r.pool.Exec(ctx, `UPDATE safety_settings SET refuse_words = $1, review_words = $2, hide_after = $3, alert_email = $4, require_terms = $5`,
		s.RefuseWords, s.ReviewWords, s.HideAfter, s.AlertEmail, s.RequireTerms)
	if err != nil {
		return fmt.Errorf("save safety settings: %w", err)
	}
	return nil
}

// Add files a report with a copy of what it is about: the spot's texts, or content when given.
// The same person reporting the same thing again changes nothing.
func (r *SafetyRepository) Add(ctx context.Context, rep model.Report) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO reports (kind, reason, urgent, reporter_id, spot_id, person_id, spot_title, person_name, content, photo_url)
		SELECT $1, $2, $3, $4, s.id, p.id, COALESCE(s.title, ''), COALESCE(p.name, ''),
		       CASE WHEN $7 <> '' OR s.id IS NULL THEN $7 ELSE concat_ws(E'\n', NULLIF(s.message, ''), NULLIF(s.host_note, ''), NULLIF(s.location_name, '')) END, $8
		FROM (SELECT 1) one
		LEFT JOIN spots s ON s.id = $5
		LEFT JOIN persons p ON p.id = COALESCE($6, s.owner_id)
		WHERE (s.id IS NOT NULL OR p.id IS NOT NULL)
		  AND NOT EXISTS (
			SELECT 1 FROM reports o
			WHERE $1 = 'user' AND o.kind = 'user' AND o.handled_at IS NULL AND o.reporter_id = $4 AND o.reason = $2
			  AND o.spot_id IS NOT DISTINCT FROM s.id AND o.person_id IS NOT DISTINCT FROM p.id)`,
		rep.Kind, rep.Reason, rep.Urgent, rep.ReporterID, rep.SpotID, rep.PersonID, rep.Content, rep.PhotoURL)
	if err != nil {
		return fmt.Errorf("add report: %w", err)
	}
	return nil
}

// HoldSpot hides a spot from everyone but its host.
func (r *SafetyRepository) HoldSpot(ctx context.Context, spotID uuid.UUID) error {
	if _, err := r.pool.Exec(ctx, `UPDATE spots SET held = true WHERE id = $1`, spotID); err != nil {
		return fmt.Errorf("hold spot: %w", err)
	}
	return nil
}

// HoldIfReported hides the spot once this many different people have an open report on it.
// True when it was hidden now.
func (r *SafetyRepository) HoldIfReported(ctx context.Context, spotID uuid.UUID, people int) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE spots SET held = true WHERE id = $1 AND NOT held
		  AND (SELECT COUNT(DISTINCT reporter_id) FROM reports WHERE spot_id = $1 AND kind = 'user' AND handled_at IS NULL) >= $2`, spotID, people)
	if err != nil {
		return false, fmt.Errorf("hold reported spot: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// ReleaseSpot shows a held spot again.
func (r *SafetyRepository) ReleaseSpot(ctx context.Context, spotID uuid.UUID) error {
	if _, err := r.pool.Exec(ctx, `UPDATE spots SET held = false, unannounced = false WHERE id = $1`, spotID); err != nil {
		return fmt.Errorf("release spot: %w", err)
	}
	return nil
}

const reportColumns = `r.id, r.kind, r.reason, r.urgent, r.reporter_id, COALESCE(rp.name, ''), r.spot_id, r.person_id, r.spot_title, r.person_name,
	r.content, r.photo_url, COALESCE(s.held, false), COALESCE(p.locked, false), r.created_at, r.outcome, r.handled_by, r.handled_at
	FROM reports r
	LEFT JOIN persons rp ON rp.id = r.reporter_id
	LEFT JOIN persons p ON p.id = r.person_id
	LEFT JOIN spots s ON s.id = r.spot_id`

func scanReport(row interface{ Scan(...any) error }) (model.Report, error) {
	var t model.Report
	err := row.Scan(&t.ID, &t.Kind, &t.Reason, &t.Urgent, &t.ReporterID, &t.ReporterName, &t.SpotID, &t.PersonID, &t.SpotTitle, &t.PersonName,
		&t.Content, &t.PhotoURL, &t.SpotHeld, &t.PersonLocked, &t.CreatedAt, &t.Outcome, &t.HandledBy, &t.HandledAt)
	return t, err
}

// List gives the open reports, urgent ones first, or the handled ones, latest first.
func (r *SafetyRepository) List(ctx context.Context, open bool, page, pageSize int) ([]model.Report, int, error) {
	where, order := `r.handled_at IS NULL`, `r.urgent DESC, r.created_at`
	if !open {
		where, order = `r.handled_at IS NOT NULL`, `r.handled_at DESC`
	}
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM reports r WHERE `+where).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count reports: %w", err)
	}
	rows, err := r.pool.Query(ctx, `SELECT `+reportColumns+` WHERE `+where+` ORDER BY `+order+` LIMIT $1 OFFSET $2`, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list reports: %w", err)
	}
	defer rows.Close()
	reports := []model.Report{}
	for rows.Next() {
		t, err := scanReport(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan report: %w", err)
		}
		reports = append(reports, t)
	}
	return reports, total, rows.Err()
}

func (r *SafetyRepository) Find(ctx context.Context, id uuid.UUID) (*model.Report, error) {
	t, err := scanReport(r.pool.QueryRow(ctx, `SELECT `+reportColumns+` WHERE r.id = $1`, id))
	if err != nil {
		return nil, fmt.Errorf("find report: %w", err)
	}
	return &t, nil
}

// Close marks the report handled, and with it the other open reports the same action settles:
// all but photos about the spot, or everything about the person when they are locked.
func (r *SafetyRepository) Close(ctx context.Context, rep *model.Report, outcome, by string) error {
	var spotID, personID *uuid.UUID
	switch outcome {
	case model.ActionLockPerson:
		personID = rep.PersonID
	case model.ActionDismiss, model.ActionRemoveSpot:
		spotID = rep.SpotID
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE reports SET outcome = $2, handled_by = $3, handled_at = NOW()
		WHERE handled_at IS NULL AND (id = $1 OR (spot_id = $4 AND kind <> 'photo') OR person_id = $5)`,
		rep.ID, outcome, by, spotID, personID)
	if err != nil {
		return fmt.Errorf("close report: %w", err)
	}
	return nil
}

// AddPhoto keeps a new photo (of a spot when spotID is set, else of the person) until it is approved,
// in place of one still waiting. It returns the file that is no longer needed, if any.
func (r *SafetyRepository) AddPhoto(ctx context.Context, spotID, personID *uuid.UUID, url string) (string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	table, id := photoOf(spotID, personID)
	var old string
	if err := tx.QueryRow(ctx, `SELECT pending_photo_url FROM `+table+` WHERE id = $1 FOR UPDATE`, id).Scan(&old); err != nil {
		return "", fmt.Errorf("read waiting photo: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE `+table+` SET pending_photo_url = $2 WHERE id = $1`, id, url); err != nil {
		return "", fmt.Errorf("save waiting photo: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM reports WHERE kind = 'photo' AND handled_at IS NULL AND photo_url = $1`, old); err != nil {
		return "", fmt.Errorf("drop old photo report: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO reports (kind, reason, spot_id, person_id, spot_title, person_name, photo_url)
		SELECT 'photo', 'photo', s.id, p.id, COALESCE(s.title, ''), p.name, $3
		FROM persons p LEFT JOIN spots s ON s.id = $1
		WHERE p.id = COALESCE($2, s.owner_id)`, spotID, personID, url); err != nil {
		return "", fmt.Errorf("add photo report: %w", err)
	}
	return old, tx.Commit(ctx)
}

// SettlePhoto approves or rejects the waiting photo of a report and returns the file no longer needed.
func (r *SafetyRepository) SettlePhoto(ctx context.Context, rep *model.Report, approve bool) (string, error) {
	table, id := photoOf(rep.SpotID, rep.PersonID)
	var unused string
	err := r.pool.QueryRow(ctx, `
		WITH old AS (SELECT id, photo_url FROM `+table+` WHERE id = $1 AND pending_photo_url = $2 FOR UPDATE)
		UPDATE `+table+` t SET photo_url = CASE WHEN $3 THEN $2 ELSE t.photo_url END, pending_photo_url = ''
		FROM old WHERE t.id = old.id
		RETURNING CASE WHEN $3 THEN old.photo_url ELSE $2 END`, id, rep.PhotoURL, approve).Scan(&unused)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil // the photo, its spot or its owner is gone: only the report is left to close
	}
	if err != nil {
		return "", fmt.Errorf("settle photo: %w", err)
	}
	return unused, nil
}

func photoOf(spotID, personID *uuid.UUID) (string, *uuid.UUID) {
	if spotID != nil {
		return "spots", spotID
	}
	return "persons", personID
}

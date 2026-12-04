package handler_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/outsy/server/internal/handler"
	"github.com/outsy/server/internal/model"
)

type mockRatingRepo struct{ created int }

func (m *mockRatingRepo) Create(ctx context.Context, req model.CreateRatingRequest) (uuid.UUID, error) {
	m.created++
	return uuid.New(), nil
}
func (m *mockRatingRepo) Delete(ctx context.Context, id uuid.UUID, ownerID *uuid.UUID) error {
	return nil
}
func (m *mockRatingRepo) List(ctx context.Context, filter model.RatingFilter) ([]model.RatingListItem, int, error) {
	return nil, 0, nil
}
func (m *mockRatingRepo) GetSpotSummary(ctx context.Context, spotID uuid.UUID) (*model.SpotRatingSummary, error) {
	return &model.SpotRatingSummary{SpotID: spotID}, nil
}

func rateSpot(t *testing.T, spot *model.Spot, rater uuid.UUID) (int, *mockRatingRepo) {
	t.Helper()
	repo := &mockRatingRepo{}
	spots := &mockSpotRepo{findByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Spot, error) { return spot, nil }}
	h := handler.NewRatingHandler(repo, spots)

	body := fmt.Sprintf(`{"person_id":%q,"spot_id":%q,"score":4,"comment":""}`, rater, spot.ID)
	req := httptest.NewRequest(http.MethodPost, "/ratings", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	h.Create(rec, handler.WithTestAppEntity(req, "person", rater))
	return rec.Code, repo
}

func TestCreateRating_StartedSpot(t *testing.T) {
	started := time.Now().Add(-time.Hour)
	owner := uuid.New()
	code, repo := rateSpot(t, &model.Spot{ID: uuid.New(), OwnerID: &owner, EventStart: &started}, uuid.New())
	if code != http.StatusCreated || repo.created != 1 {
		t.Fatalf("expected 201 and a saved rating, got %d (saved %d)", code, repo.created)
	}
}

func TestCreateRating_NotStartedYet(t *testing.T) {
	later := time.Now().Add(time.Hour)
	owner := uuid.New()
	code, repo := rateSpot(t, &model.Spot{ID: uuid.New(), OwnerID: &owner, EventStart: &later}, uuid.New())
	if code != http.StatusBadRequest || repo.created != 0 {
		t.Fatalf("expected 400 and nothing saved, got %d (saved %d)", code, repo.created)
	}
}

func TestCreateRating_OwnSpotForbidden(t *testing.T) {
	started := time.Now().Add(-time.Hour)
	owner := uuid.New()
	code, repo := rateSpot(t, &model.Spot{ID: uuid.New(), OwnerID: &owner, EventStart: &started}, owner)
	if code != http.StatusForbidden || repo.created != 0 {
		t.Fatalf("expected 403 and nothing saved, got %d (saved %d)", code, repo.created)
	}
}

package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/handler"
	"github.com/outsy/server/internal/model"
)

type mockSignalRepo struct {
	createFn       func(ctx context.Context, req model.RaiseSignalRequest) (uuid.UUID, error)
	findBySpotFn  func(ctx context.Context, spotID uuid.UUID) ([]model.SignalListItem, error)
	cancelFn       func(ctx context.Context, signalID uuid.UUID, ownerID *uuid.UUID) error
	findByPersonFn func(ctx context.Context, personID uuid.UUID) ([]model.SignalPersonItem, error)
	countBySpotFn  func(ctx context.Context, spotID uuid.UUID) (model.SignalCounts, error)
}

func (m *mockSignalRepo) CountBySpot(ctx context.Context, spotID uuid.UUID) (model.SignalCounts, error) {
	return m.countBySpotFn(ctx, spotID)
}

func (m *mockSignalRepo) Create(ctx context.Context, req model.RaiseSignalRequest) (uuid.UUID, error) {
	return m.createFn(ctx, req)
}
func (m *mockSignalRepo) FindBySpot(ctx context.Context, spotID uuid.UUID) ([]model.SignalListItem, error) {
	return m.findBySpotFn(ctx, spotID)
}
func (m *mockSignalRepo) Cancel(ctx context.Context, signalID uuid.UUID, ownerID *uuid.UUID) error {
	if m.cancelFn != nil {
		return m.cancelFn(ctx, signalID, ownerID)
	}
	return nil
}
func (m *mockSignalRepo) SetMessage(ctx context.Context, signalID, personID uuid.UUID, message string) error {
	return nil
}
func (m *mockSignalRepo) ListLatest(ctx context.Context, spotID *uuid.UUID, state string, page, pageSize int) ([]model.SignalAdminItem, int, error) {
	return nil, 0, nil
}
func (m *mockSignalRepo) FindByPerson(ctx context.Context, personID uuid.UUID) ([]model.SignalPersonItem, error) {
	if m.findByPersonFn != nil {
		return m.findByPersonFn(ctx, personID)
	}
	return nil, nil
}

func TestRaiseSignal(t *testing.T) {
	expectedID := uuid.New()
	personID := uuid.New()
	spotID := uuid.New()
	mock := &mockSignalRepo{
		createFn: func(ctx context.Context, req model.RaiseSignalRequest) (uuid.UUID, error) {
			if req.PersonID != personID {
				t.Errorf("unexpected person ID: %s", req.PersonID)
			}
			if req.SpotID != spotID {
				t.Errorf("unexpected spot ID: %s", req.SpotID)
			}
			if req.Lat != 32.08 || req.Lng != 34.78 {
				t.Errorf("unexpected location: lat=%f lng=%f", req.Lat, req.Lng)
			}
			if req.Message != "need food" {
				t.Errorf("unexpected message: %s", req.Message)
			}
			return expectedID, nil
		},
	}

	h := handler.NewSignalHandler(mock)
	body, _ := json.Marshal(model.RaiseSignalRequest{
		PersonID: personID, SpotID: spotID, Lat: 32.08, Lng: 34.78, Message: "need food",
	})
	req := httptest.NewRequest(http.MethodPost, "/signals", bytes.NewReader(body))
	req = handler.WithTestAppEntity(req, "person", personID)
	rec := httptest.NewRecorder()

	h.RaiseSignal(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var envelope struct {
		Data model.IDResponse `json:"data"`
	}
	json.NewDecoder(rec.Body).Decode(&envelope)
	if envelope.Data.ID != expectedID {
		t.Fatalf("expected ID %s, got %s", expectedID, envelope.Data.ID)
	}
}

func TestRaiseSignal_MissingSpotID(t *testing.T) {
	h := handler.NewSignalHandler(&mockSignalRepo{})

	body, _ := json.Marshal(model.RaiseSignalRequest{
		PersonID: uuid.New(), Lat: 32.0, Lng: 34.0,
	})
	req := httptest.NewRequest(http.MethodPost, "/signals", bytes.NewReader(body))
	req = handler.WithTestAdmin(req)
	rec := httptest.NewRecorder()

	h.RaiseSignal(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestRaiseSignal_MissingLocation(t *testing.T) {
	h := handler.NewSignalHandler(&mockSignalRepo{})

	body, _ := json.Marshal(model.RaiseSignalRequest{
		PersonID: uuid.New(), SpotID: uuid.New(),
	})
	req := httptest.NewRequest(http.MethodPost, "/signals", bytes.NewReader(body))
	req = handler.WithTestAdmin(req)
	rec := httptest.NewRecorder()

	h.RaiseSignal(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestFindBySpot(t *testing.T) {
	spotID := uuid.New()
	expected := []model.SignalListItem{
		{
			ID:          uuid.New(),
			PersonID:    uuid.New(),
			PersonName:  "Alice",
			PersonPhone: "555-1234",
			Lat:         32.08,
			Lng:         34.78,
			Message:     "hungry",
			CreatedAt:   time.Now(),
			ExpiresAt:   time.Now().Add(30 * time.Minute),
		},
	}
	mock := &mockSignalRepo{
		findBySpotFn: func(ctx context.Context, tID uuid.UUID) ([]model.SignalListItem, error) {
			if tID != spotID {
				t.Errorf("unexpected spot ID: %s", tID)
			}
			return expected, nil
		},
	}

	ownerID := uuid.New()
	h := handler.NewSignalHandler(mock, spotOwnedBy(ownerID))

	rec := httptest.NewRecorder()
	h.FindBySpot(rec, handler.WithTestAppEntity(spotSignalsRequest(spotID, ""), "person", ownerID))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var envelope struct {
		Data []model.SignalListItem `json:"data"`
	}
	json.NewDecoder(rec.Body).Decode(&envelope)
	if len(envelope.Data) != 1 {
		t.Fatalf("expected 1 signal, got %d", len(envelope.Data))
	}
	if envelope.Data[0].PersonName != "Alice" {
		t.Fatalf("expected person name Alice, got %s", envelope.Data[0].PersonName)
	}
}

func spotOwnedBy(ownerID uuid.UUID) *mockSpotRepo {
	return &mockSpotRepo{findByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Spot, error) {
		return &model.Spot{ID: id, OwnerID: &ownerID}, nil
	}}
}

func spotSignalsRequest(spotID uuid.UUID, suffix string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("spotId", spotID.String())
	req := httptest.NewRequest(http.MethodGet, "/spots/"+spotID.String()+"/signals"+suffix, nil)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func TestFindBySpot_NotOwnerForbidden(t *testing.T) {
	mock := &mockSignalRepo{
		findBySpotFn: func(ctx context.Context, id uuid.UUID) ([]model.SignalListItem, error) {
			t.Fatal("pulse details must not be loaded for a non-owner")
			return nil, nil
		},
	}
	h := handler.NewSignalHandler(mock, spotOwnedBy(uuid.New()))

	rec := httptest.NewRecorder()
	h.FindBySpot(rec, handler.WithTestAppEntity(spotSignalsRequest(uuid.New(), ""), "person", uuid.New()))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

func TestCountBySpot(t *testing.T) {
	spotID := uuid.New()
	mock := &mockSignalRepo{
		countBySpotFn: func(ctx context.Context, id uuid.UUID) (model.SignalCounts, error) {
			if id != spotID {
				t.Errorf("unexpected spot ID: %s", id)
			}
			return model.SignalCounts{Interested: 4, Committed: 2, Here: 3}, nil
		},
	}
	h := handler.NewSignalHandler(mock)

	rec := httptest.NewRecorder()
	h.CountBySpot(rec, handler.WithTestAppEntity(spotSignalsRequest(spotID, "/summary"), "person", uuid.New()))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var envelope struct {
		Data model.SignalCounts `json:"data"`
	}
	json.NewDecoder(rec.Body).Decode(&envelope)
	if envelope.Data != (model.SignalCounts{Interested: 4, Committed: 2, Here: 3}) {
		t.Fatalf("unexpected counts: %+v", envelope.Data)
	}
}

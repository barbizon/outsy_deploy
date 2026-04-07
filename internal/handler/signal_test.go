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
			if req.DurationMinutes != 30 {
				t.Errorf("unexpected duration: %d", req.DurationMinutes)
			}
			return expectedID, nil
		},
	}

	h := handler.NewSignalHandler(mock)
	body, _ := json.Marshal(model.RaiseSignalRequest{
		PersonID: personID, SpotID: spotID, Lat: 32.08, Lng: 34.78, Message: "need food", DurationMinutes: 30,
	})
	req := httptest.NewRequest(http.MethodPost, "/signals", bytes.NewReader(body))
	req = handler.WithTestAppEntity(req, "person", personID)
	rec := httptest.NewRecorder()

	h.RaiseSignal(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var resp model.IDResponse
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp.ID != expectedID {
		t.Fatalf("expected ID %s, got %s", expectedID, resp.ID)
	}
}

func TestRaiseSignal_InvalidDuration(t *testing.T) {
	h := handler.NewSignalHandler(&mockSignalRepo{})

	tests := []struct {
		name     string
		duration int
	}{
		{"too short", 5},
		{"too long", 1441},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(model.RaiseSignalRequest{
				PersonID: uuid.New(), SpotID: uuid.New(), Lat: 32.0, Lng: 34.0, Message: "", DurationMinutes: tt.duration,
			})
			req := httptest.NewRequest(http.MethodPost, "/signals", bytes.NewReader(body))
			req = handler.WithTestAdmin(req)
			rec := httptest.NewRecorder()

			h.RaiseSignal(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", rec.Code)
			}
		})
	}
}

func TestRaiseSignal_MissingSpotID(t *testing.T) {
	h := handler.NewSignalHandler(&mockSignalRepo{})

	body, _ := json.Marshal(model.RaiseSignalRequest{
		PersonID: uuid.New(), Lat: 32.0, Lng: 34.0, DurationMinutes: 60,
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
		PersonID: uuid.New(), SpotID: uuid.New(), DurationMinutes: 60,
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

	h := handler.NewSignalHandler(mock)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("spotId", spotID.String())
	req := httptest.NewRequest(http.MethodGet, "/spots/"+spotID.String()+"/signals", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.FindBySpot(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resp []model.SignalListItem
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp) != 1 {
		t.Fatalf("expected 1 signal, got %d", len(resp))
	}
	if resp[0].PersonName != "Alice" {
		t.Fatalf("expected person name Alice, got %s", resp[0].PersonName)
	}
}

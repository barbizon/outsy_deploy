package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/handler"
	"github.com/outsy/server/internal/model"
)

// --- Mock ---

type mockSpotRepo struct {
	createFn           func(ctx context.Context, req model.RegisterSpotRequest) (uuid.UUID, error)
	updateFn           func(ctx context.Context, id uuid.UUID, req model.UpdateSpotRequest) error
	updateStatusFn     func(ctx context.Context, id uuid.UUID, active bool) error
	updateLocationFn   func(ctx context.Context, id uuid.UUID, lat, lng float64, locationName string) error
	findByIDFn         func(ctx context.Context, id uuid.UUID) (*model.Spot, error)
	findNearbyFn       func(ctx context.Context, lat, lng, radiusKm float64, q string, activeFilter *bool, page, pageSize int, excludeOwner *uuid.UUID, personID *uuid.UUID) ([]model.SpotNearby, int, error)
	listFn             func(ctx context.Context, q string, state string, page, pageSize int, personID *uuid.UUID) ([]model.SpotListItem, int, error)
	deleteFn           func(ctx context.Context, id uuid.UUID) error
	bulkDeleteFn       func(ctx context.Context, ids []uuid.UUID) error
	undropFn           func(ctx context.Context, spotID uuid.UUID) error
	setCirclesFn       func(ctx context.Context, spotID uuid.UUID, circleIDs []uuid.UUID) error
	deactivateSiblingsFn func(ctx context.Context, spotID uuid.UUID) error
	findByOwnerFn      func(ctx context.Context, ownerID uuid.UUID) ([]model.Spot, error)
	findHistoryFn      func(ctx context.Context, ownerID uuid.UUID) ([]model.Spot, error)
	hidden             bool // CanSee answers no
}

func (m *mockSpotRepo) CanSee(ctx context.Context, spotID, personID uuid.UUID) (bool, error) {
	return !m.hidden, nil
}

func (m *mockSpotRepo) Create(ctx context.Context, req model.RegisterSpotRequest) (uuid.UUID, error) {
	return m.createFn(ctx, req)
}
func (m *mockSpotRepo) Update(ctx context.Context, id uuid.UUID, req model.UpdateSpotRequest) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, id, req)
	}
	return nil
}
func (m *mockSpotRepo) UpdateStatus(ctx context.Context, id uuid.UUID, active bool) error {
	return m.updateStatusFn(ctx, id, active)
}
func (m *mockSpotRepo) UpdateLocation(ctx context.Context, id uuid.UUID, lat, lng float64, locationName string) error {
	return m.updateLocationFn(ctx, id, lat, lng, locationName)
}
func (m *mockSpotRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Spot, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, nil
}
func (m *mockSpotRepo) FindNearby(ctx context.Context, lat, lng, radiusKm float64, q string, activeFilter *bool, page, pageSize int, excludeOwner *uuid.UUID, personID *uuid.UUID) ([]model.SpotNearby, int, error) {
	return m.findNearbyFn(ctx, lat, lng, radiusKm, q, activeFilter, page, pageSize, excludeOwner, personID)
}
func (m *mockSpotRepo) List(ctx context.Context, q string, state string, page, pageSize int, personID *uuid.UUID) ([]model.SpotListItem, int, error) {
	return m.listFn(ctx, q, state, page, pageSize, personID)
}
func (m *mockSpotRepo) SetHostNote(ctx context.Context, id uuid.UUID, note string) error { return nil }
func (m *mockSpotRepo) FindByOwner(ctx context.Context, ownerID uuid.UUID) ([]model.Spot, error) {
	if m.findByOwnerFn != nil {
		return m.findByOwnerFn(ctx, ownerID)
	}
	return nil, nil
}
func (m *mockSpotRepo) FindHistory(ctx context.Context, ownerID uuid.UUID) ([]model.Spot, error) {
	if m.findHistoryFn != nil {
		return m.findHistoryFn(ctx, ownerID)
	}
	return nil, nil
}
func (m *mockSpotRepo) DeactivateSiblings(ctx context.Context, spotID uuid.UUID) error {
	if m.deactivateSiblingsFn != nil {
		return m.deactivateSiblingsFn(ctx, spotID)
	}
	return nil
}
func (m *mockSpotRepo) Undrop(ctx context.Context, spotID uuid.UUID) error {
	if m.undropFn != nil {
		return m.undropFn(ctx, spotID)
	}
	return nil
}
func (m *mockSpotRepo) SetCircles(ctx context.Context, spotID uuid.UUID, circleIDs []uuid.UUID) error {
	if m.setCirclesFn != nil {
		return m.setCirclesFn(ctx, spotID, circleIDs)
	}
	return nil
}
func (m *mockSpotRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}
func (m *mockSpotRepo) BulkDelete(ctx context.Context, ids []uuid.UUID) error {
	if m.bulkDeleteFn != nil {
		return m.bulkDeleteFn(ctx, ids)
	}
	return nil
}

// --- Tests ---

func TestUpdateStatus(t *testing.T) {
	spotID := uuid.New()
	var capturedActive bool
	mock := &mockSpotRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Spot, error) {
			return &model.Spot{ID: spotID}, nil
		},
		updateStatusFn: func(ctx context.Context, id uuid.UUID, active bool) error {
			if id != spotID {
				t.Errorf("unexpected spot ID: %s", id)
			}
			capturedActive = active
			return nil
		},
	}

	h := handler.NewSpotHandler(mock)
	body, _ := json.Marshal(model.UpdateStatusRequest{Active: true})
	req := httptest.NewRequest(http.MethodPut, "/spots/"+spotID.String()+"/status", bytes.NewReader(body))
	req = handler.WithTestAdmin(req)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("spotId", spotID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.UpdateStatus(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !capturedActive {
		t.Fatal("expected active=true")
	}
}

func TestUpdateLocation(t *testing.T) {
	spotID := uuid.New()
	var capturedLat, capturedLng float64
	mock := &mockSpotRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Spot, error) {
			return &model.Spot{ID: spotID}, nil
		},
		updateLocationFn: func(ctx context.Context, id uuid.UUID, lat, lng float64, locationName string) error {
			if id != spotID {
				t.Errorf("unexpected spot ID: %s", id)
			}
			capturedLat = lat
			capturedLng = lng
			return nil
		},
	}

	h := handler.NewSpotHandler(mock)
	body, _ := json.Marshal(model.UpdateLocationRequest{Lat: 32.0853, Lng: 34.7818})
	req := httptest.NewRequest(http.MethodPost, "/spots/"+spotID.String()+"/location", bytes.NewReader(body))
	req = handler.WithTestAdmin(req)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("spotId", spotID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.UpdateLocation(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if capturedLat != 32.0853 || capturedLng != 34.7818 {
		t.Fatalf("unexpected coords: %f, %f", capturedLat, capturedLng)
	}
}

func TestFindNearbySpots(t *testing.T) {
	expected := []model.SpotNearby{
		{ID: uuid.New(), Name: "Fruit Spot", Phone: "+123", Active: true, Lat: 32.08, Lng: 34.78, Distance: 0.5},
	}
	mock := &mockSpotRepo{
		findNearbyFn: func(ctx context.Context, lat, lng, radiusKm float64, q string, activeFilter *bool, page, pageSize int, excludeOwner *uuid.UUID, personID *uuid.UUID) ([]model.SpotNearby, int, error) {
			if lat != 32.0 || lng != 34.0 || radiusKm != 5.0 {
				t.Errorf("unexpected args: lat=%f lng=%f radius=%f", lat, lng, radiusKm)
			}
			if activeFilter != nil {
				t.Errorf("expected nil activeFilter, got %v", *activeFilter)
			}
			if page != 1 || pageSize != 20 {
				t.Errorf("expected page=1 pageSize=20, got page=%d pageSize=%d", page, pageSize)
			}
			return expected, 1, nil
		},
	}

	h := handler.NewSpotHandler(mock)
	req := httptest.NewRequest(http.MethodGet, "/spots/nearby?lat=32.0&lng=34.0&radius=5.0", nil)
	rec := httptest.NewRecorder()

	h.FindNearby(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var envelope struct {
		Data []model.SpotNearby `json:"data"`
	}
	json.NewDecoder(rec.Body).Decode(&envelope)
	if len(envelope.Data) != 1 || envelope.Data[0].Name != "Fruit Spot" {
		t.Fatalf("unexpected response data: %+v", envelope.Data)
	}
}

func TestFindNearbySpots_WithActiveFilter(t *testing.T) {
	mock := &mockSpotRepo{
		findNearbyFn: func(ctx context.Context, lat, lng, radiusKm float64, q string, activeFilter *bool, page, pageSize int, excludeOwner *uuid.UUID, personID *uuid.UUID) ([]model.SpotNearby, int, error) {
			if activeFilter == nil || *activeFilter != false {
				t.Errorf("expected activeFilter=false")
			}
			if page != 2 || pageSize != 10 {
				t.Errorf("expected page=2 pageSize=10, got page=%d pageSize=%d", page, pageSize)
			}
			return []model.SpotNearby{}, 0, nil
		},
	}

	h := handler.NewSpotHandler(mock)
	req := httptest.NewRequest(http.MethodGet, "/spots/nearby?lat=32.0&lng=34.0&radius=5.0&active=false&page=2&page_size=10", nil)
	rec := httptest.NewRecorder()

	h.FindNearby(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestListSpots(t *testing.T) {
	expected := []model.SpotListItem{
		{ID: uuid.New(), Name: "Fruit Spot", Phone: "+123", Active: true},
	}
	mock := &mockSpotRepo{
		listFn: func(ctx context.Context, q string, state string, page, pageSize int, personID *uuid.UUID) ([]model.SpotListItem, int, error) {
			if q != "" {
				t.Errorf("expected empty q, got %q", q)
			}
			if state != "" {
				t.Errorf("expected no state filter")
			}
			if page != 1 || pageSize != 20 {
				t.Errorf("expected page=1 pageSize=20, got page=%d pageSize=%d", page, pageSize)
			}
			return expected, 1, nil
		},
	}

	h := handler.NewSpotHandler(mock)
	req := handler.WithTestAdmin(httptest.NewRequest(http.MethodGet, "/spots", nil))
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resp struct {
		Data  []model.SpotListItem `json:"data"`
		Total int                  `json:"total"`
	}
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.Data) != 1 || resp.Data[0].Name != "Fruit Spot" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.Total != 1 {
		t.Fatalf("expected total=1, got %d", resp.Total)
	}
}

func TestListSpots_ActiveFilter(t *testing.T) {
	mock := &mockSpotRepo{
		listFn: func(ctx context.Context, q string, state string, page, pageSize int, personID *uuid.UUID) ([]model.SpotListItem, int, error) {
			if state != "upcoming" {
				t.Errorf("expected state=upcoming")
			}
			return []model.SpotListItem{}, 0, nil
		},
	}

	h := handler.NewSpotHandler(mock)
	req := handler.WithTestAdmin(httptest.NewRequest(http.MethodGet, "/spots?state=upcoming&page=1&page_size=10", nil))
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestListSpots_SearchQuery(t *testing.T) {
	mock := &mockSpotRepo{
		listFn: func(ctx context.Context, q string, state string, page, pageSize int, personID *uuid.UUID) ([]model.SpotListItem, int, error) {
			if q != "fruit" {
				t.Errorf("expected q='fruit', got %q", q)
			}
			return []model.SpotListItem{
				{ID: uuid.New(), Name: "Fruit Spot", Title: "Fresh Fruits"},
			}, 1, nil
		},
	}

	h := handler.NewSpotHandler(mock)
	req := handler.WithTestAdmin(httptest.NewRequest(http.MethodGet, "/spots?q=fruit", nil))
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resp struct {
		Data []model.SpotListItem `json:"data"`
	}
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.Data) != 1 {
		t.Fatalf("expected 1 spot, got %d", len(resp.Data))
	}
}

func TestFindNearbySpots_MissingParams(t *testing.T) {
	h := handler.NewSpotHandler(&mockSpotRepo{})
	req := httptest.NewRequest(http.MethodGet, "/spots/nearby?lat=32.0", nil)
	rec := httptest.NewRecorder()

	h.FindNearby(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

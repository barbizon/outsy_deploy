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
	createFn              func(ctx context.Context, req model.RegisterSpotRequest) (uuid.UUID, error)
	updateFn              func(ctx context.Context, id uuid.UUID, req model.UpdateSpotRequest) error
	updateStatusFn        func(ctx context.Context, id uuid.UUID, active bool) error
	updateLocationFn      func(ctx context.Context, id uuid.UUID, lat, lng float64) error
	findByIDFn            func(ctx context.Context, id uuid.UUID) (*model.Spot, error)
	findNearbyFn          func(ctx context.Context, lat, lng, radiusKm float64, activeFilter *bool, page, pageSize int, excludeOwner *uuid.UUID) ([]model.SpotNearby, int, error)
	listFn                func(ctx context.Context, q string, activeFilter *bool, page, pageSize int) ([]model.SpotListItem, int, error)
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
func (m *mockSpotRepo) UpdateLocation(ctx context.Context, id uuid.UUID, lat, lng float64) error {
	return m.updateLocationFn(ctx, id, lat, lng)
}
func (m *mockSpotRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Spot, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, nil
}
func (m *mockSpotRepo) FindNearby(ctx context.Context, lat, lng, radiusKm float64, activeFilter *bool, page, pageSize int, excludeOwner *uuid.UUID) ([]model.SpotNearby, int, error) {
	return m.findNearbyFn(ctx, lat, lng, radiusKm, activeFilter, page, pageSize, excludeOwner)
}
func (m *mockSpotRepo) List(ctx context.Context, q string, activeFilter *bool, page, pageSize int) ([]model.SpotListItem, int, error) {
	return m.listFn(ctx, q, activeFilter, page, pageSize)
}
func (m *mockSpotRepo) FindByPhoneAndEmail(ctx context.Context, phone, email string) (*model.Spot, error) {
	return nil, nil
}
func (m *mockSpotRepo) FindByOwner(ctx context.Context, ownerID uuid.UUID, archived bool) ([]model.Spot, error) {
	return nil, nil
}
func (m *mockSpotRepo) DeactivateSiblings(ctx context.Context, spotID uuid.UUID) error {
	return nil
}
func (m *mockSpotRepo) Archive(ctx context.Context, spotID uuid.UUID) error {
	return nil
}

// --- Tests ---

func TestRegisterSpot(t *testing.T) {
	expectedID := uuid.New()
	mock := &mockSpotRepo{
		createFn: func(ctx context.Context, req model.RegisterSpotRequest) (uuid.UUID, error) {
			if req.Name != "Fruit Spot" || req.Phone != "+1234567890" {
				t.Errorf("unexpected args: name=%s phone=%s", req.Name, req.Phone)
			}
			return expectedID, nil
		},
	}

	h := handler.NewSpotHandler(mock)
	body, _ := json.Marshal(model.RegisterSpotRequest{Name: "Fruit Spot", Phone: "+1234567890", Title: "Fresh Fruits", Message: "Best fruits in town"})
	req := httptest.NewRequest(http.MethodPost, "/spots/register", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	h.Register(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var resp model.IDResponse
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp.ID != expectedID {
		t.Fatalf("expected ID %s, got %s", expectedID, resp.ID)
	}
}

func TestRegisterSpot_EmptyName(t *testing.T) {
	h := handler.NewSpotHandler(&mockSpotRepo{})
	body, _ := json.Marshal(model.RegisterSpotRequest{Name: "", Phone: "+1234567890"})
	req := httptest.NewRequest(http.MethodPost, "/spots/register", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	h.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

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
		updateLocationFn: func(ctx context.Context, id uuid.UUID, lat, lng float64) error {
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
		findNearbyFn: func(ctx context.Context, lat, lng, radiusKm float64, activeFilter *bool, page, pageSize int, excludeOwner *uuid.UUID) ([]model.SpotNearby, int, error) {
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
	var resp model.PaginatedSpots
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.Spots) != 1 || resp.Spots[0].Name != "Fruit Spot" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.Total != 1 || resp.Page != 1 || resp.PageSize != 20 {
		t.Fatalf("unexpected pagination: total=%d page=%d pageSize=%d", resp.Total, resp.Page, resp.PageSize)
	}
}

func TestFindNearbySpots_WithActiveFilter(t *testing.T) {
	mock := &mockSpotRepo{
		findNearbyFn: func(ctx context.Context, lat, lng, radiusKm float64, activeFilter *bool, page, pageSize int, excludeOwner *uuid.UUID) ([]model.SpotNearby, int, error) {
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
		listFn: func(ctx context.Context, q string, activeFilter *bool, page, pageSize int) ([]model.SpotListItem, int, error) {
			if q != "" {
				t.Errorf("expected empty q, got %q", q)
			}
			if activeFilter != nil {
				t.Errorf("expected nil activeFilter")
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
	var resp model.PaginatedSpotList
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.Spots) != 1 || resp.Spots[0].Name != "Fruit Spot" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.Total != 1 {
		t.Fatalf("expected total=1, got %d", resp.Total)
	}
}

func TestListSpots_ActiveFilter(t *testing.T) {
	mock := &mockSpotRepo{
		listFn: func(ctx context.Context, q string, activeFilter *bool, page, pageSize int) ([]model.SpotListItem, int, error) {
			if activeFilter == nil || *activeFilter != true {
				t.Errorf("expected activeFilter=true")
			}
			return []model.SpotListItem{}, 0, nil
		},
	}

	h := handler.NewSpotHandler(mock)
	req := handler.WithTestAdmin(httptest.NewRequest(http.MethodGet, "/spots?active=true&page=1&page_size=10", nil))
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestListSpots_SearchQuery(t *testing.T) {
	mock := &mockSpotRepo{
		listFn: func(ctx context.Context, q string, activeFilter *bool, page, pageSize int) ([]model.SpotListItem, int, error) {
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
	var resp model.PaginatedSpotList
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.Spots) != 1 {
		t.Fatalf("expected 1 spot, got %d", len(resp.Spots))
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

package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/outsy/server/internal/handler"
	"github.com/outsy/server/internal/model"
)

type mockPersonRepo struct {
	createFn    func(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error)
	updateFn    func(ctx context.Context, id uuid.UUID, req model.UpdatePersonRequest) error
	findByIDFn  func(ctx context.Context, id uuid.UUID) (*model.Person, error)
	listFn      func(ctx context.Context, filter model.PersonFilter) ([]model.PersonListItem, int, error)
	setLockedFn func(ctx context.Context, id uuid.UUID, locked bool) error
}

func (m *mockPersonRepo) Create(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error) {
	return m.createFn(ctx, req)
}
func (m *mockPersonRepo) Update(ctx context.Context, id uuid.UUID, req model.UpdatePersonRequest) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, id, req)
	}
	return nil
}
func (m *mockPersonRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Person, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, nil
}
func (m *mockPersonRepo) FindByPhoneHashAndEmail(ctx context.Context, phoneHash, email string) (*model.Person, error) {
	return nil, nil
}
func (m *mockPersonRepo) List(ctx context.Context, filter model.PersonFilter) ([]model.PersonListItem, int, error) {
	return m.listFn(ctx, filter)
}
func (m *mockPersonRepo) SetLocked(ctx context.Context, id uuid.UUID, locked bool) error {
	if m.setLockedFn != nil {
		return m.setLockedFn(ctx, id, locked)
	}
	return nil
}

func TestRegisterPerson(t *testing.T) {
	expectedID := uuid.New()
	mock := &mockPersonRepo{
		createFn: func(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error) {
			if req.Name != "John" || req.Phone != "+9876543210" {
				t.Errorf("unexpected args: name=%s phone=%s", req.Name, req.Phone)
			}
			return expectedID, nil
		},
	}

	h := handler.NewPersonHandler(mock)
	body, _ := json.Marshal(model.RegisterPersonRequest{Name: "John", Phone: "+9876543210"})
	req := httptest.NewRequest(http.MethodPost, "/persons/register", bytes.NewReader(body))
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

func TestRegisterPerson_EmptyPhone(t *testing.T) {
	h := handler.NewPersonHandler(&mockPersonRepo{})
	body, _ := json.Marshal(model.RegisterPersonRequest{Name: "John", Phone: ""})
	req := httptest.NewRequest(http.MethodPost, "/persons/register", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	h.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestListPersons(t *testing.T) {
	expected := []model.PersonListItem{
		{ID: uuid.New(), Name: "John", Phone: "+123"},
	}
	mock := &mockPersonRepo{
		listFn: func(ctx context.Context, filter model.PersonFilter) ([]model.PersonListItem, int, error) {
			if filter.GetPage() != 1 || filter.GetPageSize() != 20 {
				t.Errorf("expected page=1 pageSize=20, got page=%d pageSize=%d", filter.GetPage(), filter.GetPageSize())
			}
			return expected, 1, nil
		},
	}

	h := handler.NewPersonHandler(mock)
	req := handler.WithTestAdmin(httptest.NewRequest(http.MethodGet, "/persons", nil))
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resp model.PaginatedPersonList
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.Persons) != 1 || resp.Persons[0].Name != "John" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

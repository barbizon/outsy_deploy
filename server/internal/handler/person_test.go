package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/filestore"
	"github.com/outsy/server/internal/handler"
	"github.com/outsy/server/internal/model"
)

type mockPersonRepo struct {
	createFn       func(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error)
	updateFn       func(ctx context.Context, id uuid.UUID, req model.UpdatePersonRequest) error
	findByIDFn     func(ctx context.Context, id uuid.UUID) (*model.Person, error)
	listFn         func(ctx context.Context, filter model.PersonFilter) ([]model.PersonListItem, int, error)
	consented      []uuid.UUID
	setLockedFn    func(ctx context.Context, id uuid.UUID, locked bool) error
	getUserTypesFn func(ctx context.Context) ([]model.UserType, error)

	findByPhoneHashFn  func(ctx context.Context, phoneHash string) ([]model.Person, error)
	upgradePhoneHashFn func(ctx context.Context, id uuid.UUID, phone, phoneHash string) error
	deleteAccountFn    func(ctx context.Context, id uuid.UUID) ([]string, error)
}

func (m *mockPersonRepo) DeleteAccount(ctx context.Context, id uuid.UUID) ([]string, error) {
	if m.deleteAccountFn != nil {
		return m.deleteAccountFn(ctx, id)
	}
	return nil, nil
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
func (m *mockPersonRepo) FindByPhoneHash(ctx context.Context, phoneHash string) ([]model.Person, error) {
	if m.findByPhoneHashFn != nil {
		return m.findByPhoneHashFn(ctx, phoneHash)
	}
	return nil, nil
}
func (m *mockPersonRepo) UpgradePhoneHash(ctx context.Context, id uuid.UUID, phone, phoneHash string) error {
	if m.upgradePhoneHashFn != nil {
		return m.upgradePhoneHashFn(ctx, id, phone, phoneHash)
	}
	return nil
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
func (m *mockPersonRepo) SetConsent(ctx context.Context, id uuid.UUID, termsVersion int) error {
	m.consented = append(m.consented, id)
	return nil
}
func (m *mockPersonRepo) GetUserTypes(ctx context.Context) ([]model.UserType, error) {
	if m.getUserTypesFn != nil {
		return m.getUserTypesFn(ctx)
	}
	return nil, nil
}
func (m *mockPersonRepo) CreateUserType(ctx context.Context, req model.CreateUserTypeRequest) error {
	return nil
}
func (m *mockPersonRepo) UpdateUserType(ctx context.Context, id int, req model.UpdateUserTypeRequest) error {
	return nil
}
func (m *mockPersonRepo) ListBusinessServices(ctx context.Context) ([]model.BusinessService, error) {
	return nil, nil
}
func (m *mockPersonRepo) CreateBusinessService(ctx context.Context, req model.CreateBusinessServiceRequest) (int, error) {
	return 0, nil
}
func (m *mockPersonRepo) UpdateBusinessService(ctx context.Context, id int, req model.UpdateBusinessServiceRequest) error {
	return nil
}
func (m *mockPersonRepo) DeleteBusinessService(ctx context.Context, id int) error {
	return nil
}
func (m *mockPersonRepo) ListUserServices(ctx context.Context, userID uuid.UUID) ([]model.UserService, error) {
	return nil, nil
}
func (m *mockPersonRepo) ListUserServiceInstances(ctx context.Context, userID uuid.UUID) ([]model.UserServiceInstance, error) {
	return nil, nil
}
func (m *mockPersonRepo) GetUserServiceInstance(ctx context.Context, userID, instanceID uuid.UUID) (*model.UserServiceInstance, error) {
	return nil, nil
}
func (m *mockPersonRepo) CreateUserServiceInstance(ctx context.Context, userID uuid.UUID, req model.CreateUserServiceInstanceRequest) (uuid.UUID, error) {
	return uuid.Nil, nil
}
func (m *mockPersonRepo) UpdateUserServiceInstance(ctx context.Context, userID uuid.UUID, instanceID uuid.UUID, req model.UpdateUserServiceInstanceRequest) error {
	return nil
}
func (m *mockPersonRepo) DeleteUserServiceInstance(ctx context.Context, userID uuid.UUID, instanceID uuid.UUID) error {
	return nil
}
func (m *mockPersonRepo) UpsertUserService(ctx context.Context, userID uuid.UUID, serviceID int, req model.UpdateUserServiceRequest) error {
	return nil
}

func TestRegisterPerson(t *testing.T) {
	expectedID := uuid.New()
	mock := &mockPersonRepo{
		createFn: func(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error) {
			if req.Name != "John" || req.Phone != "+972542355525" {
				t.Errorf("unexpected args: name=%s phone=%s", req.Name, req.Phone)
			}
			return expectedID, nil
		},
	}

	h := handler.NewPersonHandler(mock, nil)
	body, _ := json.Marshal(model.RegisterPersonRequest{Name: "John", Phone: "+972542355525"})
	req := httptest.NewRequest(http.MethodPost, "/persons/register", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	h.Register(rec, req)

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

func TestRegisterPerson_EmptyPhone(t *testing.T) {
	h := handler.NewPersonHandler(&mockPersonRepo{}, nil)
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

	h := handler.NewPersonHandler(mock, nil)
	req := handler.WithTestAdmin(httptest.NewRequest(http.MethodGet, "/persons", nil))
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var envelope struct {
		Data []model.PersonListItem `json:"data"`
	}
	json.NewDecoder(rec.Body).Decode(&envelope)
	if len(envelope.Data) != 1 || envelope.Data[0].Name != "John" {
		t.Fatalf("unexpected response data: %+v", envelope.Data)
	}
}

func TestListUserTypes(t *testing.T) {
	expected := []model.UserType{
		{ID: 0, Name: "Free"},
		{ID: 1, Name: "Business Basic"},
	}
	mock := &mockPersonRepo{
		getUserTypesFn: func(ctx context.Context) ([]model.UserType, error) {
			return expected, nil
		},
	}

	h := handler.NewPersonHandler(mock, nil)
	req := httptest.NewRequest(http.MethodGet, "/persons/types", nil)
	rec := httptest.NewRecorder()

	h.ListUserTypes(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resp struct {
		Data []model.UserType `json:"data"`
	}
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp.Data) != 2 || resp.Data[0].Name != "Free" || resp.Data[1].Name != "Business Basic" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func deleteAccountRequest(personID uuid.UUID) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("personId", personID.String())
	req := httptest.NewRequest(http.MethodDelete, "/persons/"+personID.String(), nil)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func TestDeleteAccount_Self(t *testing.T) {
	personID := uuid.New()
	var deleted uuid.UUID
	h := handler.NewPersonHandler(&mockPersonRepo{
		deleteAccountFn: func(ctx context.Context, id uuid.UUID) ([]string, error) { deleted = id; return nil, nil },
	}, nil)

	rec := httptest.NewRecorder()
	h.DeleteAccount(rec, handler.WithTestAppEntity(deleteAccountRequest(personID), "person", personID))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body)
	}
	if deleted != personID {
		t.Fatalf("expected %s deleted, got %s", personID, deleted)
	}
}

func TestDeleteAccount_OtherPersonForbidden(t *testing.T) {
	h := handler.NewPersonHandler(&mockPersonRepo{
		deleteAccountFn: func(ctx context.Context, id uuid.UUID) ([]string, error) {
			t.Fatal("must not delete another person's account")
			return nil, nil
		},
	}, nil)

	rec := httptest.NewRecorder()
	h.DeleteAccount(rec, handler.WithTestAppEntity(deleteAccountRequest(uuid.New()), "person", uuid.New()))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

func TestDeleteAccount_RemovesPhotoFiles(t *testing.T) {
	dir := t.TempDir()
	store := filestore.New(dir)
	personPhoto, _ := store.SaveFile("photos/me.jpg", strings.NewReader("jpg"))
	spotPhoto, _ := store.SaveFile("photos/spot.jpg", strings.NewReader("jpg"))
	keep, _ := store.SaveFile("photos/other.jpg", strings.NewReader("jpg"))

	personID := uuid.New()
	h := handler.NewPersonHandler(&mockPersonRepo{
		deleteAccountFn: func(ctx context.Context, id uuid.UUID) ([]string, error) {
			return []string{personPhoto, spotPhoto}, nil
		},
	}, store)

	rec := httptest.NewRecorder()
	h.DeleteAccount(rec, handler.WithTestAppEntity(deleteAccountRequest(personID), "person", personID))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	for _, gone := range []string{"me.jpg", "spot.jpg"} {
		if _, err := os.Stat(filepath.Join(dir, "photos", gone)); !os.IsNotExist(err) {
			t.Errorf("%s should be deleted", gone)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "photos", "other.jpg")); err != nil {
		t.Errorf("another person's photo %s must stay: %v", keep, err)
	}
}

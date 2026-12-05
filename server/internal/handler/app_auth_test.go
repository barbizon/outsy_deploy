package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/outsy/server/internal/handler"
	"github.com/outsy/server/internal/model"
)

type mockAppTokenRepo struct{ codesSet int }

func (m *mockAppTokenRepo) SetVerifyCode(ctx context.Context, entityType string, entityID uuid.UUID, codeHash string, expiresAt time.Time) error {
	m.codesSet++
	return nil
}
func (m *mockAppTokenRepo) GetVerifyCode(ctx context.Context, entityType string, entityID uuid.UUID) (string, time.Time, error) {
	return "", time.Time{}, nil
}
func (m *mockAppTokenRepo) ClearVerifyCode(ctx context.Context, entityType string, entityID uuid.UUID) error {
	return nil
}
func (m *mockAppTokenRepo) CreateAppToken(ctx context.Context, token, entityType string, entityID uuid.UUID) error {
	return nil
}
func (m *mockAppTokenRepo) FindByAppToken(ctx context.Context, token string) (string, uuid.UUID, error) {
	return "", uuid.Nil, nil
}
func (m *mockAppTokenRepo) DeleteAppToken(ctx context.Context, token string) error { return nil }

type mockCodeSender struct {
	sent  []string
	inApp bool
}

func (m *mockCodeSender) InApp() bool { return m.inApp }

func (m *mockCodeSender) SendCode(ctx context.Context, to, code string) error {
	m.sent = append(m.sent, to)
	return nil
}

type authFixture struct {
	repo   *mockPersonRepo
	tokens *mockAppTokenRepo
	sender *mockCodeSender
	h      *handler.AppAuthHandler
}

func newAuthFixture() *authFixture {
	model.SetDefaultPhoneRegion("IL")
	f := &authFixture{repo: &mockPersonRepo{}, tokens: &mockAppTokenRepo{}, sender: &mockCodeSender{}}
	f.h = handler.NewAppAuthHandler(f.repo, f.tokens, f.sender)
	return f
}

func (f *authFixture) authenticate(t *testing.T, phone, email string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(model.AppAuthRequest{Phone: phone, Email: email, Role: "person"})
	rec := httptest.NewRecorder()
	f.h.Authenticate(rec, httptest.NewRequest(http.MethodPost, "/app/auth", bytes.NewReader(body)))
	return rec
}

func TestAuthenticate_NewPhoneCreatesWithNormalizedPhone(t *testing.T) {
	f := newAuthFixture()
	id := uuid.New()
	f.repo.createFn = func(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error) {
		if req.Phone != "+972542355525" {
			t.Errorf("expected normalized phone, got %q", req.Phone)
		}
		return id, nil
	}

	rec := f.authenticate(t, "054-235-5525", "a@example.com")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body)
	}
	if len(f.sender.sent) != 1 || f.tokens.codesSet != 1 {
		t.Fatalf("expected one code sent, got sent=%d stored=%d", len(f.sender.sent), f.tokens.codesSet)
	}
}

func TestAuthenticate_CodeInAppSendsNoEmail(t *testing.T) {
	f := newAuthFixture()
	f.sender.inApp = true
	f.repo.createFn = func(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error) {
		return uuid.New(), nil
	}

	rec := f.authenticate(t, "054-235-5525", "a@example.com")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body)
	}
	if len(f.sender.sent) != 0 {
		t.Fatalf("expected no email, got %d", len(f.sender.sent))
	}
	if !regexp.MustCompile(`"code":"\d{6}"`).Match(rec.Body.Bytes()) {
		t.Fatalf("expected a 6-digit code in the response, got %s", rec.Body)
	}
}

func TestAuthenticate_InvalidPhone(t *testing.T) {
	f := newAuthFixture()
	rec := f.authenticate(t, "12", "a@example.com")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestAuthenticate_SamePhoneSameEmailDifferentCaseReusesAccount(t *testing.T) {
	f := newAuthFixture()
	existing := model.Person{ID: uuid.New(), Email: "Family@Example.com"}
	f.repo.findByPhoneHashFn = func(ctx context.Context, hash string) ([]model.Person, error) {
		if hash != model.HashPhone("+972542355525") {
			t.Errorf("unexpected hash lookup")
		}
		return []model.Person{{ID: uuid.New(), Email: "other@example.com"}, existing}, nil
	}
	f.repo.createFn = func(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error) {
		t.Fatal("must not create a second account")
		return uuid.Nil, nil
	}

	rec := f.authenticate(t, "0542355525", "family@example.com")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body)
	}
	var env struct {
		Data map[string]string `json:"data"`
	}
	json.NewDecoder(rec.Body).Decode(&env)
	if env.Data["entity_id"] != existing.ID.String() {
		t.Fatalf("expected entity %s, got %s", existing.ID, env.Data["entity_id"])
	}
	if len(f.sender.sent) != 1 {
		t.Fatalf("expected code sent")
	}
}

func TestAuthenticate_SamePhoneDifferentEmailCreatesSeparateAccount(t *testing.T) {
	f := newAuthFixture()
	owner := model.Person{ID: uuid.New(), Email: "owner@example.com"}
	newID := uuid.New()
	f.repo.findByPhoneHashFn = func(ctx context.Context, hash string) ([]model.Person, error) {
		return []model.Person{owner}, nil
	}
	f.repo.createFn = func(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error) {
		if req.Email != "someone@example.com" || req.Phone != "+972542355525" {
			t.Errorf("unexpected create request: %+v", req)
		}
		return newID, nil
	}

	rec := f.authenticate(t, "0542355525", "someone@example.com")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body)
	}
	var env struct {
		Data map[string]string `json:"data"`
	}
	json.NewDecoder(rec.Body).Decode(&env)
	if env.Data["entity_id"] != newID.String() {
		t.Fatalf("expected new entity %s, got %s", newID, env.Data["entity_id"])
	}
	if len(f.sender.sent) != 1 || f.sender.sent[0] == owner.Email {
		t.Fatalf("code must go only to the new account's email, sent: %v", f.sender.sent)
	}
}

func TestAuthenticate_LegacyHashIsUpgraded(t *testing.T) {
	f := newAuthFixture()
	legacy := model.Person{ID: uuid.New(), Email: "a@example.com", PhoneProtected: true}
	var upgraded bool
	f.repo.findByPhoneHashFn = func(ctx context.Context, hash string) ([]model.Person, error) {
		if hash == model.HashPhone("0542355525") {
			return []model.Person{legacy}, nil
		}
		return nil, nil
	}
	f.repo.upgradePhoneHashFn = func(ctx context.Context, id uuid.UUID, phone, hash string) error {
		upgraded = id == legacy.ID && phone == "+972542355525" && hash == model.HashPhone("+972542355525")
		return nil
	}
	f.repo.createFn = func(ctx context.Context, req model.RegisterPersonRequest) (uuid.UUID, error) {
		t.Fatal("must not create an account")
		return uuid.Nil, nil
	}

	rec := f.authenticate(t, "0542355525", "a@example.com")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body)
	}
	if !upgraded {
		t.Fatal("legacy row was not upgraded to the normalized hash")
	}
}

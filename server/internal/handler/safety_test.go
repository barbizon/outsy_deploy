package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/handler"
	"github.com/outsy/server/internal/model"
)

// mockSafety is a SafetyStore that remembers the reports and what was held.
type mockSafety struct {
	handler.SafetyStore
	settings model.SafetySettings
	reports  []model.Report
	held     []uuid.UUID
}

func (m *mockSafety) Settings(ctx context.Context) (model.SafetySettings, error) {
	return m.settings, nil
}
func (m *mockSafety) Add(ctx context.Context, rep model.Report) error {
	m.reports = append(m.reports, rep)
	return nil
}
func (m *mockSafety) HoldSpot(ctx context.Context, id uuid.UUID) error {
	m.held = append(m.held, id)
	return nil
}

func newSafety(t *testing.T, store *mockSafety) *handler.Safety {
	t.Helper()
	store.settings.RefuseWords, store.settings.ReviewWords = "cocaine", "weed"
	s, err := handler.NewSafety(store, &mockPersonRepo{}, &mockSpotRepo{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func postAs(me uuid.UUID, params map[string]uuid.UUID, body any) *http.Request {
	raw, _ := json.Marshal(body)
	rctx := chi.NewRouteContext()
	for k, v := range params {
		rctx.URLParams.Add(k, v.String())
	}
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(raw))
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	return handler.WithTestAppEntity(req, "person", me)
}

func TestCreateActivity_Checked(t *testing.T) {
	for title, want := range map[string]struct {
		code    int
		held    bool
		reports int
	}{
		"Coffee":        {http.StatusCreated, false, 0},
		"Weed and chat": {http.StatusCreated, true, 1},
		"Cocaine":       {http.StatusUnprocessableEntity, false, 0},
	} {
		t.Run(title, func(t *testing.T) {
			me, created := uuid.New(), []model.RegisterSpotRequest{}
			store := &mockSafety{}
			h := handler.NewPersonHandler(&mockPersonRepo{findByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Person, error) {
				return &model.Person{ID: id, Name: "Dana"}, nil
			}}, nil, &mockSpotRepo{createFn: func(ctx context.Context, req model.RegisterSpotRequest) (uuid.UUID, error) {
				created = append(created, req)
				return uuid.New(), nil
			}})
			h.Safety = newSafety(t, store)
			rec := httptest.NewRecorder()
			h.CreateActivity(rec, postAs(me, map[string]uuid.UUID{"personId": me}, model.CreateActivityRequest{Title: title}))
			if rec.Code != want.code || len(store.reports) != want.reports {
				t.Fatalf("got %d with %d reports: %s", rec.Code, len(store.reports), rec.Body)
			}
			if rec.Code == http.StatusCreated && created[0].Held != want.held {
				t.Fatalf("held = %v", created[0].Held)
			}
			if rec.Code != http.StatusCreated && (len(created) > 0 || !strings.Contains(rec.Body.String(), "TEXT_REFUSED")) {
				t.Fatalf("a refused spot was created or has no code: %s", rec.Body)
			}
		})
	}
}

// A spot the team approved can still move its time; only new text is checked.
func TestUpdateSpot_ChecksChangedText(t *testing.T) {
	host := uuid.New()
	for title, held := range map[string]int{"Weed": 0, "Weed again": 1} {
		store := &mockSafety{}
		h := handler.NewSpotHandler(&mockSpotRepo{findByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Spot, error) {
			return &model.Spot{ID: id, OwnerID: &host, Title: "Weed"}, nil
		}})
		h.Safety = newSafety(t, store)
		rec := httptest.NewRecorder()
		h.Update(rec, postAs(host, map[string]uuid.UUID{"spotId": uuid.New()}, model.UpdateSpotRequest{Name: "Dana", Phone: "+972542345678", Title: title}))
		if rec.Code != http.StatusOK || len(store.held) != held {
			t.Errorf("%q: got %d, held %d times", title, rec.Code, len(store.held))
		}
	}
}

func TestRequireConsent(t *testing.T) {
	for _, required := range []bool{false, true} {
		s := newSafety(t, &mockSafety{settings: model.SafetySettings{RequireTerms: required}})
		rec := httptest.NewRecorder()
		s.RequireConsent(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})).ServeHTTP(rec, postAs(uuid.New(), nil, nil))
		if refused := rec.Code == http.StatusForbidden; refused != required {
			t.Errorf("required %v: got %d", required, rec.Code)
		}
	}
}

func TestConsent_Under18(t *testing.T) {
	rec := httptest.NewRecorder()
	newSafety(t, &mockSafety{}).Consent(rec, postAs(uuid.New(), nil, model.ConsentRequest{BirthDate: "2020-01-01", TermsVersion: model.TermsVersion}))
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "UNDER_AGE") {
		t.Fatalf("got %d: %s", rec.Code, rec.Body)
	}
}

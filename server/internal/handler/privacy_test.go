package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/handler"
	"github.com/outsy/server/internal/model"
)

func getAs(caller uuid.UUID, param string, id uuid.UUID) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(param, id.String())
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	return handler.WithTestAppEntity(req, "person", caller)
}

func TestGetPerson_OnlyYourself(t *testing.T) {
	me := uuid.New()
	h := handler.NewPersonHandler(&mockPersonRepo{findByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Person, error) {
		return &model.Person{ID: id, Email: "host@example.com"}, nil
	}}, nil)
	for name, c := range map[string]struct {
		id   uuid.UUID
		want int
	}{"me": {me, http.StatusOK}, "someone else": {uuid.New(), http.StatusForbidden}} {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.Get(rec, getAs(me, "personId", c.id))
			if rec.Code != c.want {
				t.Fatalf("expected %d, got %d", c.want, rec.Code)
			}
		})
	}
}

func TestGetSpot_ContactsAndVisibility(t *testing.T) {
	host, guest := uuid.New(), uuid.New()
	const phone, email = "+972501234567", "host@example.com"
	for name, c := range map[string]struct {
		caller   uuid.UUID
		hidden   bool
		want     int
		contacts bool
	}{
		"host sees own contacts":     {host, false, http.StatusOK, true},
		"guest gets masked contacts": {guest, false, http.StatusOK, false},
		"guest may not see it":       {guest, true, http.StatusNotFound, false},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &mockSpotRepo{hidden: c.hidden, findByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Spot, error) {
				return &model.Spot{ID: id, OwnerID: &host, Phone: phone, Email: email}, nil
			}}
			rec := httptest.NewRecorder()
			handler.NewSpotHandler(repo).Get(rec, getAs(c.caller, "spotId", uuid.New()))
			if rec.Code != c.want {
				t.Fatalf("expected %d, got %d", c.want, rec.Code)
			}
			body := rec.Body.String()
			if got := strings.Contains(body, phone) && strings.Contains(body, email); got != c.contacts {
				t.Fatalf("full contacts shown = %v, want %v: %s", got, c.contacts, body)
			}
			if !c.contacts && (strings.Contains(body, phone) || strings.Contains(body, email)) {
				t.Fatalf("contact leaked: %s", body)
			}
		})
	}
}

package handler_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/handler"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/push"
)

type mockPush struct {
	saved   map[string]uuid.UUID
	removed []string
	off     []string
	enabled bool
	sent    []push.Message
	kinds   []string
	to      []uuid.UUID
	going   []uuid.UUID
	near    []model.PersonNearPlace
	mu      sync.Mutex
}

func (m *mockPush) Save(ctx context.Context, personID uuid.UUID, token, lang string) error {
	m.saved[token] = personID
	return nil
}
func (m *mockPush) KindsOff(ctx context.Context, personID uuid.UUID) ([]string, error) {
	return m.off, nil
}
func (m *mockPush) SetKind(ctx context.Context, personID uuid.UUID, kind string, on bool) error {
	if !on {
		m.off = append(m.off, kind)
	}
	return nil
}
func (m *mockPush) PeopleGoing(ctx context.Context, spotID uuid.UUID) ([]uuid.UUID, error) {
	return m.going, nil
}
func (m *mockPush) CircleMembers(ctx context.Context, circleIDs []uuid.UUID) ([]uuid.UUID, error) {
	return m.going, nil
}
func (m *mockPush) PeopleNear(ctx context.Context, lat, lng float64, categories []string, matchInterests bool) ([]model.PersonNearPlace, error) {
	return m.near, nil
}
func (m *mockPush) CountBySpot(ctx context.Context, spotID uuid.UUID) (model.SignalCounts, error) {
	return model.SignalCounts{Interested: 1, Committed: 2}, nil
}
func (m *mockPush) Delete(ctx context.Context, token string) error {
	m.removed = append(m.removed, token)
	return nil
}
func (m *mockPush) Enabled() bool { return m.enabled }
func (m *mockPush) Notify(ctx context.Context, personID uuid.UUID, kind string, build func(lang string) push.Message) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, build("en"))
	m.kinds = append(m.kinds, kind)
	m.to = append(m.to, personID)
	return 1, nil
}

func (m *mockPush) wait(t *testing.T, n int) {
	t.Helper()
	for i := 0; i < 100; i++ {
		m.mu.Lock()
		got := len(m.sent)
		m.mu.Unlock()
		if got >= n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected %d notifications, got %d", n, len(m.sent))
}

func newPushHandler(enabled bool) (*handler.PushHandler, *mockPush) {
	m := &mockPush{saved: map[string]uuid.UUID{}, enabled: enabled}
	return handler.NewPushHandler(m, m), m
}

func withPersonID(req *http.Request, id uuid.UUID) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("personId", id.String())
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func TestPushToken_SavedForTheCaller(t *testing.T) {
	h, m := newPushHandler(true)
	person := uuid.New()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/push/token", bytes.NewBufferString(`{"token":"abc"}`))
	h.SaveToken(rec, handler.WithTestAppEntity(req, "person", person))
	if rec.Code != http.StatusOK || m.saved["abc"] != person {
		t.Fatalf("expected the token saved for the caller, got %d %v", rec.Code, m.saved)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/push/token", bytes.NewBufferString(`{"token":" "}`))
	h.SaveToken(rec, handler.WithTestAppEntity(req, "person", person))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty token: expected 400, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/push/token", bytes.NewBufferString(`{"token":"abc"}`))
	h.RemoveToken(rec, handler.WithTestAppEntity(req, "person", person))
	if rec.Code != http.StatusOK || len(m.removed) != 1 {
		t.Fatalf("expected the token removed, got %d %v", rec.Code, m.removed)
	}
}

func TestPushTest_AdminOnlyAndCarriesTheSpot(t *testing.T) {
	h, m := newPushHandler(true)
	person := uuid.New()
	body := `{"title":"Hello","body":"Test","spot_id":"s1"}`

	rec := httptest.NewRecorder()
	req := withPersonID(httptest.NewRequest(http.MethodPost, "/persons/x/push-test", bytes.NewBufferString(body)), person)
	h.SendTest(rec, handler.WithTestAppEntity(req, "person", person))
	if rec.Code != http.StatusForbidden || len(m.sent) != 0 {
		t.Fatalf("app user: expected 403 and nothing sent, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = withPersonID(httptest.NewRequest(http.MethodPost, "/persons/x/push-test", bytes.NewBufferString(body)), person)
	h.SendTest(rec, handler.WithTestAdmin(req))
	if rec.Code != http.StatusOK || len(m.sent) != 1 || m.sent[0].Data["spot_id"] != "s1" {
		t.Fatalf("admin: expected one message with the spot, got %d %v", rec.Code, m.sent)
	}
}

func TestPushTest_OffWithoutFirebaseKey(t *testing.T) {
	h, m := newPushHandler(false)
	rec := httptest.NewRecorder()
	req := withPersonID(httptest.NewRequest(http.MethodPost, "/persons/x/push-test", bytes.NewBufferString(`{"title":"Hello"}`)), uuid.New())
	h.SendTest(rec, handler.WithTestAdmin(req))
	if rec.Code != http.StatusServiceUnavailable || len(m.sent) != 0 {
		t.Fatalf("expected 503 and nothing sent, got %d", rec.Code)
	}
}

func TestPushSettings_AllOnUntilTurnedOff(t *testing.T) {
	h, _ := newPushHandler(true)
	person := uuid.New()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/push/settings", bytes.NewBufferString(`{"kind":"pulse","on":false}`))
	h.SetSetting(rec, handler.WithTestAppEntity(req, "person", person))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/push/settings", bytes.NewBufferString(`{"kind":"weather","on":false}`))
	h.SetSetting(rec, handler.WithTestAppEntity(req, "person", person))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown kind: expected 400, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.GetSettings(rec, handler.WithTestAppEntity(httptest.NewRequest(http.MethodGet, "/push/settings", nil), "person", person))
	body := rec.Body.String()
	if !strings.Contains(body, `"pulse":false`) || !strings.Contains(body, `"spot_change":true`) || !strings.Contains(body, `"reminder":true`) {
		t.Fatalf("expected pulse off and the rest on, got %s", body)
	}
}

func TestNotifications_HostHearsOncePerSpotInTenMinutes(t *testing.T) {
	_, m := newPushHandler(true)
	n := handler.NewNotifications(m, m, m, m)
	host := uuid.New()
	spot := &model.Spot{ID: uuid.New(), OwnerID: &host, Title: "Volleyball"}

	n.PulseRaised(spot)
	n.PulseRaised(spot)
	m.wait(t, 1)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 1 || m.to[0] != host || m.kinds[0] != push.KindPulse {
		t.Fatalf("expected one pulse notification to the host, got %v %v", m.kinds, m.to)
	}
	if m.sent[0].Title != "Volleyball" || m.sent[0].Body != "2 going · 1 interested" || m.sent[0].Data["spot_id"] != spot.ID.String() {
		t.Fatalf("unexpected message: %+v", m.sent[0])
	}
}

func TestNotifications_SpotChangeGoesToPeopleGoingNotTheHost(t *testing.T) {
	_, m := newPushHandler(true)
	n := handler.NewNotifications(m, m, m, m)
	host, guest := uuid.New(), uuid.New()
	m.going = []uuid.UUID{host, guest}
	spot := &model.Spot{ID: uuid.New(), OwnerID: &host, Title: "Volleyball"}

	n.SpotMoved(spot, "North beach")
	m.wait(t, 1)
	n.SpotCancelled(spot)
	m.wait(t, 2)

	if len(m.sent) != 2 || m.to[0] != guest || m.to[1] != guest || m.kinds[0] != push.KindSpotChange {
		t.Fatalf("expected two notifications to the guest only, got %v", m.to)
	}
	if m.sent[0].Body != "New place: North beach" || m.sent[1].Body != "This spot was cancelled" {
		t.Fatalf("unexpected texts: %q, %q", m.sent[0].Body, m.sent[1].Body)
	}
}

func TestNotifications_CircleMembersAreInvited(t *testing.T) {
	_, m := newPushHandler(true)
	n := handler.NewNotifications(m, m, m, m)
	host, friend := uuid.New(), uuid.New()
	m.going = []uuid.UUID{friend}

	n.SpotDropped(uuid.New(), host, "Dana", "Coffee", nil)
	n.SpotDropped(uuid.New(), host, "Dana", "Coffee", []uuid.UUID{uuid.New()})
	m.wait(t, 1)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 1 || m.to[0] != friend || m.sent[0].Title != "Dana invites you" || m.sent[0].Body != "Coffee" {
		t.Fatalf("expected one invitation to the friend, got %+v", m.sent)
	}
}

func TestNotifications_NewSpotNearAPlace(t *testing.T) {
	_, m := newPushHandler(true)
	n := handler.NewNotifications(m, m, m, m)
	host, neighbour := uuid.New(), uuid.New()
	m.near = []model.PersonNearPlace{{PersonID: host, Kind: "home"}, {PersonID: neighbour, Kind: "home", Meters: 312}}

	n.SpotPlaced(&model.Spot{ID: uuid.New(), OwnerID: &host, Title: "Padel", Categories: []string{"sports"}, IsPrivate: true}, 32, 34)
	n.SpotPlaced(&model.Spot{ID: uuid.New(), OwnerID: &host, Name: "Dana", Title: "Padel", Categories: []string{"sports"}}, 32, 34)
	m.wait(t, 1)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 1 || m.to[0] != neighbour || m.sent[0].Title != "Dana dropped a spot" || m.sent[0].Body != "Padel · 300 m from home" {
		t.Fatalf("expected one notification to the neighbour, got %+v", m.sent)
	}
}

func TestNotifications_NamedFavouriteIsInTheTitle(t *testing.T) {
	_, m := newPushHandler(true)
	n := handler.NewNotifications(m, m, m, m)
	m.near = []model.PersonNearPlace{{PersonID: uuid.New(), Kind: "star", Label: "Gym", Meters: 1240}}

	n.SpotPlaced(&model.Spot{ID: uuid.New(), Title: "Run", Categories: []string{"sports"}}, 32, 34)
	m.wait(t, 1)

	if m.sent[0].Title != "New spot nearby" || m.sent[0].Body != "Run · 1.2 km from Gym" {
		t.Fatalf("expected the distance from the favourite, got %+v", m.sent[0])
	}
}

func TestNotifications_NearAPlaceStopsAtTheDailyLimit(t *testing.T) {
	_, m := newPushHandler(true)
	n := handler.NewNotifications(m, m, m, m)
	m.near = []model.PersonNearPlace{{PersonID: uuid.New(), Kind: "work"}}

	for i := 0; i < 7; i++ {
		n.SpotPlaced(&model.Spot{ID: uuid.New(), Title: "Run", Categories: []string{"sports"}}, 32, 34)
	}
	m.wait(t, 5)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 5 {
		t.Fatalf("expected 5 notifications in a day, got %d", len(m.sent))
	}
}

func TestNotifications_OneInvitePerHostWhileQuiet(t *testing.T) {
	_, m := newPushHandler(true)
	n := handler.NewNotifications(m, m, m, m)
	host, other := uuid.New(), uuid.New()
	m.going = []uuid.UUID{uuid.New()}
	circles := []uuid.UUID{uuid.New()}

	for i := 0; i < 3; i++ {
		n.SpotDropped(uuid.New(), host, "Dana", "Coffee", circles)
	}
	n.SpotDropped(uuid.New(), other, "Noa", "Run", circles)
	m.wait(t, 2)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 2 {
		t.Fatalf("expected one invite per host, got %d", len(m.sent))
	}
}

func TestNotifications_LimitsCanBeChanged(t *testing.T) {
	_, m := newPushHandler(true)
	n := handler.NewNotifications(m, m, m, m)
	n.SetLimits(model.NotificationLimits{InviteQuietMinutes: 0, NewSpotDaily: 4})
	m.going = []uuid.UUID{uuid.New()}

	for i := 0; i < 6; i++ {
		n.SpotDropped(uuid.New(), uuid.New(), "Dana", "Coffee", []uuid.UUID{uuid.New()})
	}
	m.wait(t, 4)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 4 {
		t.Fatalf("expected the daily limit of 4, got %d", len(m.sent))
	}
}

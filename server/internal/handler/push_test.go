package handler_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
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
	channel string
	removed []string
	off     []string
	enabled bool
	sent    []push.Message
	kinds   []string
	to      []uuid.UUID
	going   []uuid.UUID
	// maybe are the people in going who only tapped Maybe.
	maybe []uuid.UUID
	near  []model.PersonNearPlace
	// tz is the time zone of the phone that gets the notifications.
	tz string
	mu sync.Mutex
}

func (m *mockPush) Save(ctx context.Context, personID uuid.UUID, token, lang, tz, channel string) error {
	m.channel = channel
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
func (m *mockPush) PeopleGoing(ctx context.Context, spotID uuid.UUID, comingOnly bool) ([]uuid.UUID, error) {
	if comingOnly {
		return slices.DeleteFunc(slices.Clone(m.going), func(id uuid.UUID) bool { return slices.Contains(m.maybe, id) }), nil
	}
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
func (m *mockPush) FindByID(ctx context.Context, id uuid.UUID) (*model.Person, error) {
	return &model.Person{ID: id, Name: "Noa"}, nil
}
func (m *mockPush) Enabled() bool { return m.enabled }
func (m *mockPush) Notify(ctx context.Context, personID uuid.UUID, kind string, build func(phone push.Phone) push.Message) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, build(push.Phone{Lang: "en", TZ: m.tz}))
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

func newNotifications(m *mockPush) *handler.Notifications {
	n := handler.NewNotifications(m, m, m, m)
	n.People = m
	return n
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
	if rec.Code != http.StatusOK || m.saved["abc"] != person || m.channel != "default" {
		t.Fatalf("expected the token saved for the caller, got %d %v %q", rec.Code, m.saved, m.channel)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/push/token", bytes.NewBufferString(`{"token":"abc","channel":"silent"}`))
	h.SaveToken(rec, handler.WithTestAppEntity(req, "person", person))
	if rec.Code != http.StatusOK || m.channel != "silent" {
		t.Fatalf("expected the chosen sound saved, got %d %q", rec.Code, m.channel)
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
	n := newNotifications(m)
	host := uuid.New()
	spot := &model.Spot{ID: uuid.New(), OwnerID: &host, Title: "Volleyball"}

	guest := uuid.New()
	n.PulseRaised(spot, guest, 2, "")
	n.PulseRaised(spot, guest, 1, "")
	m.wait(t, 1)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 1 || m.to[0] != host || m.kinds[0] != push.KindPulse {
		t.Fatalf("expected one pulse notification to the host, got %v %v", m.kinds, m.to)
	}
	if m.sent[0].Title != "Noa is going" || m.sent[0].Body != "Volleyball · 2 going · 1 interested" || m.sent[0].Data["spot_id"] != spot.ID.String() {
		t.Fatalf("unexpected message: %+v", m.sent[0])
	}
}

func TestNotifications_PulseWithMessageAlwaysReachesTheHost(t *testing.T) {
	_, m := newPushHandler(true)
	n := newNotifications(m)
	host := uuid.New()
	spot := &model.Spot{ID: uuid.New(), OwnerID: &host, Title: "Volleyball"}

	n.PulseRaised(spot, uuid.New(), 2, "")
	m.wait(t, 1)
	n.PulseRaised(spot, uuid.New(), 1, "Bringing a ball")
	m.wait(t, 2)

	if m.sent[1].Title != "Noa is interested" || m.sent[1].Body != "Bringing a ball\nVolleyball · 2 going · 1 interested" {
		t.Fatalf("expected the message above the counts, got %+v", m.sent[1])
	}
}

func TestNotifications_TimesAreOnThePhonesClock(t *testing.T) {
	_, m := newPushHandler(true)
	m.tz = "Asia/Jerusalem"
	n := newNotifications(m)
	host, guest := uuid.New(), uuid.New()
	m.going = []uuid.UUID{guest}
	start := time.Date(2030, 7, 1, 15, 30, 0, 0, time.UTC)
	spot := &model.Spot{ID: uuid.New(), OwnerID: &host, Name: "Dana", Title: "Volleyball", EventStart: &start}

	n.SpotTimeChanged(spot, start)
	n.SendHeldChange(spot.ID)
	m.wait(t, 1)
	n.SpotDropped(spot, []uuid.UUID{uuid.New()})
	m.wait(t, 2)

	if m.sent[0].Body != "New time: 01.07 18:30" || m.sent[1].Body != "Volleyball · 01.07 18:30" {
		t.Fatalf("expected local times, got %q, %q", m.sent[0].Body, m.sent[1].Body)
	}
}

func TestNotifications_SpotChangeGoesToPeopleGoingNotTheHost(t *testing.T) {
	_, m := newPushHandler(true)
	n := newNotifications(m)
	host, guest := uuid.New(), uuid.New()
	m.going = []uuid.UUID{host, guest}
	spot := &model.Spot{ID: uuid.New(), OwnerID: &host, Title: "Volleyball"}

	n.SpotMoved(spot, "North beach")
	n.SendHeldChange(spot.ID)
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
	n := newNotifications(m)
	host, friend := uuid.New(), uuid.New()
	m.going = []uuid.UUID{friend}

	n.SpotDropped(&model.Spot{ID: uuid.New(), OwnerID: &host, Name: "Dana", Title: "Coffee"}, nil)
	n.SpotDropped(&model.Spot{ID: uuid.New(), OwnerID: &host, Name: "Dana", Title: "Coffee"}, []uuid.UUID{uuid.New()})
	m.wait(t, 1)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 1 || m.to[0] != friend || m.sent[0].Title != "Dana invites you" || m.sent[0].Body != "Coffee" || m.sent[0].Data["kind"] != "new_spot" {
		t.Fatalf("expected one invitation to the friend, got %+v", m.sent)
	}
}

func TestNotifications_NewSpotNearAPlace(t *testing.T) {
	_, m := newPushHandler(true)
	n := newNotifications(m)
	host, neighbour := uuid.New(), uuid.New()
	m.near = []model.PersonNearPlace{{PersonID: host, Kind: "home"}, {PersonID: neighbour, Kind: "home", Meters: 312}}

	n.SpotPlaced(&model.Spot{ID: uuid.New(), OwnerID: &host, Title: "Padel", Categories: []string{"sports"}, IsPrivate: true}, 32, 34)
	n.SpotPlaced(&model.Spot{ID: uuid.New(), OwnerID: &host, Name: "Dana", Title: "Padel", Categories: []string{"sports"}}, 32, 34)
	m.wait(t, 1)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 1 || m.to[0] != neighbour || m.sent[0].Title != "Dana dropped a spot" || m.sent[0].Body != "Padel · 300 m from home" || m.sent[0].Data["kind"] != "new_spot" {
		t.Fatalf("expected one notification to the neighbour, got %+v", m.sent)
	}
}

func TestNotifications_NamedFavouriteIsInTheTitle(t *testing.T) {
	_, m := newPushHandler(true)
	n := newNotifications(m)
	m.near = []model.PersonNearPlace{{PersonID: uuid.New(), Kind: "star", Label: "Gym", Meters: 1240}}

	n.SpotPlaced(&model.Spot{ID: uuid.New(), Title: "Run", Categories: []string{"sports"}}, 32, 34)
	m.wait(t, 1)

	if m.sent[0].Title != "New spot nearby" || m.sent[0].Body != "Run · 1.2 km from Gym" {
		t.Fatalf("expected the distance from the favourite, got %+v", m.sent[0])
	}
}

func TestNotifications_NearAPlaceStopsAtTheDailyLimit(t *testing.T) {
	_, m := newPushHandler(true)
	n := newNotifications(m)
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
	n := newNotifications(m)
	host, other := uuid.New(), uuid.New()
	m.going = []uuid.UUID{uuid.New()}
	circles := []uuid.UUID{uuid.New()}

	for i := 0; i < 3; i++ {
		n.SpotDropped(&model.Spot{ID: uuid.New(), OwnerID: &host, Name: "Dana", Title: "Coffee"}, circles)
	}
	n.SpotDropped(&model.Spot{ID: uuid.New(), OwnerID: &other, Name: "Noa", Title: "Run"}, circles)
	m.wait(t, 2)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 2 {
		t.Fatalf("expected one invite per host, got %d", len(m.sent))
	}
}

func TestNotifications_LimitsCanBeChanged(t *testing.T) {
	_, m := newPushHandler(true)
	n := newNotifications(m)
	n.SetLimits(model.NotificationLimits{InviteQuietMinutes: 0, NewSpotDaily: 4})
	m.going = []uuid.UUID{uuid.New()}

	for i := 0; i < 6; i++ {
		owner := uuid.New()
		n.SpotDropped(&model.Spot{ID: uuid.New(), OwnerID: &owner, Name: "Dana", Title: "Coffee"}, []uuid.UUID{uuid.New()})
	}
	m.wait(t, 4)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 4 {
		t.Fatalf("expected the daily limit of 4, got %d", len(m.sent))
	}
}

func TestNotifications_SavingTheSamePlaceIsNotAMove(t *testing.T) {
	_, m := newPushHandler(true)
	host, lat, lng := uuid.New(), 32.0853, 34.7818
	m.going = []uuid.UUID{uuid.New()}
	spot := &model.Spot{ID: uuid.New(), OwnerID: &host, Title: "Volleyball", Lat: &lat, Lng: &lng}
	h := handler.NewSpotHandler(&mockSpotRepo{
		findByIDFn:       func(ctx context.Context, id uuid.UUID) (*model.Spot, error) { return spot, nil },
		updateLocationFn: func(ctx context.Context, id uuid.UUID, lat, lng float64, locationName string) error { return nil },
	})
	n := newNotifications(m)
	h.Notify = n

	saveAt := func(lat float64) {
		body := `{"lat":` + strconv.FormatFloat(lat, 'f', -1, 64) + `,"lng":34.7818,"location_name":"North beach"}`
		req := handler.WithTestAdmin(httptest.NewRequest(http.MethodPost, "/spots/x/location", strings.NewReader(body)))
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("spotId", spot.ID.String())
		h.UpdateLocation(httptest.NewRecorder(), req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx)))
	}
	saveAt(32.0853)
	saveAt(32.09)
	n.SendHeldChange(spot.ID)
	m.wait(t, 1)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 1 || m.sent[0].Body != "New place: North beach" {
		t.Fatalf("expected one notification, for the real move, got %+v", m.sent)
	}
}

func TestNotifications_ChangesInARowArriveAsOne(t *testing.T) {
	_, m := newPushHandler(true)
	n := newNotifications(m)
	host, guest := uuid.New(), uuid.New()
	m.going = []uuid.UUID{guest}
	spot := &model.Spot{ID: uuid.New(), OwnerID: &host, Title: "Volleyball"}

	n.SpotMoved(spot, "South beach")
	n.SpotNote(spot, "Bring water")
	n.SpotMoved(spot, "North beach")
	time.Sleep(50 * time.Millisecond)
	if len(m.sent) != 0 {
		t.Fatalf("expected the changes to wait, got %+v", m.sent)
	}
	n.SendHeldChange(spot.ID)
	m.wait(t, 1)
	n.SendHeldChange(spot.ID)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 1 || m.sent[0].Body != "New place: North beach\nBring water" {
		t.Fatalf("expected one notification with the latest place and the note, got %+v", m.sent)
	}
}

func TestNotifications_CancellingDropsWaitingChanges(t *testing.T) {
	_, m := newPushHandler(true)
	n := newNotifications(m)
	host := uuid.New()
	m.going = []uuid.UUID{uuid.New()}
	spot := &model.Spot{ID: uuid.New(), OwnerID: &host, Title: "Volleyball"}

	n.SpotMoved(spot, "North beach")
	n.SpotCancelled(spot)
	m.wait(t, 1)
	n.SendHeldChange(spot.ID)
	time.Sleep(50 * time.Millisecond)

	if len(m.sent) != 1 || m.sent[0].Body != "This spot was cancelled" {
		t.Fatalf("expected only the cancellation, got %+v", m.sent)
	}
}

func TestNotifications_MaybeHearsOnlyTimeAndCancellation(t *testing.T) {
	_, m := newPushHandler(true)
	n := newNotifications(m)
	host, coming, maybe := uuid.New(), uuid.New(), uuid.New()
	m.going, m.maybe = []uuid.UUID{coming, maybe}, []uuid.UUID{maybe}
	spot := &model.Spot{ID: uuid.New(), OwnerID: &host, Title: "Volleyball"}

	n.SpotMoved(spot, "North beach")
	n.SendHeldChange(spot.ID)
	m.wait(t, 1)
	n.SpotTimeChanged(spot, time.Now())
	n.SpotNote(spot, "Bring water")
	n.SendHeldChange(spot.ID)
	m.wait(t, 3)
	n.SpotCancelled(spot)
	m.wait(t, 5)

	var toMaybe []string
	for i, id := range m.to {
		if id == maybe {
			toMaybe = append(toMaybe, m.sent[i].Body)
		}
	}
	if len(m.sent) != 5 || !slices.Equal(toMaybe, []string{"The time has changed", "This spot was cancelled"}) {
		t.Fatalf("expected Maybe to hear the time and the cancellation only, got %q of %d", toMaybe, len(m.sent))
	}
	if m.sent[1].Body != "The time has changed\nBring water" {
		t.Fatalf("expected the person coming to get the time and the note, got %q", m.sent[1].Body)
	}
}

package handler

import (
	"context"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/push"
)

// PushStore keeps the phones that can receive notifications and each person's switches.
type PushStore interface {
	Save(ctx context.Context, personID uuid.UUID, token, lang, tz, channel string) error
	Delete(ctx context.Context, token string) error
	KindsOff(ctx context.Context, personID uuid.UUID) ([]string, error)
	SetKind(ctx context.Context, personID uuid.UUID, kind string, on bool) error
}

// PushNotifier notifies a person; it reports how many phones got the message.
type PushNotifier interface {
	Enabled() bool
	Notify(ctx context.Context, personID uuid.UUID, kind string, build func(phone push.Phone) push.Message) (int, error)
}

type PushHandler struct {
	store    PushStore
	notifier PushNotifier
}

func NewPushHandler(store PushStore, notifier PushNotifier) *PushHandler {
	return &PushHandler{store: store, notifier: notifier}
}

func callerPerson(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	entity := AppEntityFromContext(r.Context())
	if entity == nil || entity.Type != "person" {
		writeError(w, http.StatusForbidden, "must be a person")
		return uuid.Nil, false
	}
	return entity.ID, true
}

type pushTokenRequest struct {
	Token string `json:"token"`
	// Lang is the app's language on this phone ("he"); notifications arrive in it.
	Lang string `json:"lang"`
	// TZ is the phone's time zone ("Asia/Jerusalem"); times in notifications are shown in it.
	TZ string `json:"tz"`
	// Channel is the sound chosen on this phone, one of push.Channels; older apps send none.
	Channel string `json:"channel"`
}

// SaveToken registers the caller's phone (after login, and whenever Firebase replaces the token).
func (h *PushHandler) SaveToken(w http.ResponseWriter, r *http.Request) {
	personID, ok := callerPerson(w, r)
	if !ok {
		return
	}
	var req pushTokenRequest
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Token) == "" {
		writeError(w, http.StatusBadRequest, "token is required")
		return
	}
	if req.Lang == "" {
		req.Lang = "en"
	}
	if !slices.Contains(push.Channels, req.Channel) {
		req.Channel = push.Channels[0]
	}
	if err := h.store.Save(r.Context(), personID, req.Token, req.Lang, req.TZ, req.Channel); err != nil {
		log.Printf("save push token error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to register the phone")
		return
	}
	writeNoContent(w)
}

// RemoveToken forgets the caller's phone (logout).
func (h *PushHandler) RemoveToken(w http.ResponseWriter, r *http.Request) {
	if _, ok := callerPerson(w, r); !ok {
		return
	}
	var req pushTokenRequest
	if err := decodeJSON(r, &req); err != nil || req.Token == "" {
		writeError(w, http.StatusBadRequest, "token is required")
		return
	}
	if err := h.store.Delete(r.Context(), req.Token); err != nil {
		log.Printf("delete push token error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to remove the phone")
		return
	}
	writeNoContent(w)
}

// GetSettings returns the caller's switch for every notification kind: {"pulse": true, ...}.
func (h *PushHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	personID, ok := callerPerson(w, r)
	if !ok {
		return
	}
	off, err := h.store.KindsOff(r.Context(), personID)
	if err != nil {
		log.Printf("read push settings error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to read notification settings")
		return
	}
	settings := map[string]bool{}
	for _, kind := range push.Kinds {
		settings[kind] = !slices.Contains(off, kind)
	}
	writeJSON(w, http.StatusOK, settings)
}

type pushSettingRequest struct {
	Kind string `json:"kind"`
	On   bool   `json:"on"`
}

// SetSetting turns one notification kind on or off for the caller.
func (h *PushHandler) SetSetting(w http.ResponseWriter, r *http.Request) {
	personID, ok := callerPerson(w, r)
	if !ok {
		return
	}
	var req pushSettingRequest
	if err := decodeJSON(r, &req); err != nil || !slices.Contains(push.Kinds, req.Kind) {
		writeError(w, http.StatusBadRequest, "unknown notification kind")
		return
	}
	if err := h.store.SetKind(r.Context(), personID, req.Kind, req.On); err != nil {
		log.Printf("save push setting error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to save the setting")
		return
	}
	writeNoContent(w)
}

type pushTestRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	// SpotID, when set, is the spot a tap on the notification opens.
	SpotID string `json:"spot_id"`
}

// SendTest sends a notification to one person's phones, whatever their switches say (admin console).
func (h *PushHandler) SendTest(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}
	var req pushTestRequest
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	if !h.notifier.Enabled() {
		writeError(w, http.StatusServiceUnavailable, "push is off: FIREBASE_CREDENTIALS is not set")
		return
	}
	msg := push.Message{Title: req.Title, Body: req.Body}
	if req.SpotID != "" {
		msg.Data = map[string]string{"spot_id": req.SpotID}
	}
	sent, err := h.notifier.Notify(r.Context(), personID, "", func(push.Phone) push.Message { return msg })
	if err != nil {
		log.Printf("send test push error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to send the notification")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"sent": sent})
}

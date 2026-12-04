package handler

import (
	"context"
	"log"
	"net/http"

	"github.com/outsy/server/internal/model"
)

// NotificationLimitsStore keeps the limits between restarts.
type NotificationLimitsStore interface {
	Get(ctx context.Context) (model.NotificationLimits, error)
	Save(ctx context.Context, limits model.NotificationLimits) error
}

// NotificationLimitsHandler lets admins read and change how often people are notified.
type NotificationLimitsHandler struct {
	store  NotificationLimitsStore
	notify *Notifications
}

// NewNotificationLimitsHandler also hands the stored limits to notify.
func NewNotificationLimitsHandler(store NotificationLimitsStore, notify *Notifications) *NotificationLimitsHandler {
	if limits, err := store.Get(context.Background()); err != nil {
		log.Printf("notification limits: %v", err)
	} else {
		notify.SetLimits(limits)
	}
	return &NotificationLimitsHandler{store: store, notify: notify}
}

func (h *NotificationLimitsHandler) Get(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	limits, err := h.store.Get(r.Context())
	if err != nil {
		log.Printf("notification limits: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to read limits")
		return
	}
	writeJSON(w, http.StatusOK, limits)
}

// Save applies the new limits at once.
func (h *NotificationLimitsHandler) Save(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	var limits model.NotificationLimits
	if err := decodeJSON(r, &limits); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := limits.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.store.Save(r.Context(), limits); err != nil {
		log.Printf("notification limits: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to save limits")
		return
	}
	h.notify.SetLimits(limits)
	writeNoContent(w)
}

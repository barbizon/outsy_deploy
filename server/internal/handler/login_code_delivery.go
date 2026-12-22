package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"sync"

	"github.com/outsy/server/internal/email"
	"github.com/outsy/server/internal/model"
)

// LoginCodeDeliveryStore keeps the chosen delivery between restarts.
type LoginCodeDeliveryStore interface {
	Get(ctx context.Context) (model.LoginCodeDelivery, error)
	Save(ctx context.Context, d model.LoginCodeDelivery) error
}

// LoginCodeDeliveryHandler delivers login codes the way admins chose in the console, and lets
// them read, change and try that choice.
type LoginCodeDeliveryHandler struct {
	store LoginCodeDeliveryStore
	smtp  *email.Sender

	mu      sync.RWMutex
	current model.LoginCodeDelivery
}

// NewLoginCodeDeliveryHandler loads the stored choice; until one is saved in the console the
// method is serverMethod (what the server's own settings say).
func NewLoginCodeDeliveryHandler(store LoginCodeDeliveryStore, smtp *email.Sender, serverMethod string) *LoginCodeDeliveryHandler {
	current, err := store.Get(context.Background())
	if err != nil {
		log.Printf("login code delivery: %v", err)
	}
	if current.Method == "" {
		current.Method = serverMethod
	}
	log.Printf("login codes are delivered by: %s", current.Method)
	return &LoginCodeDeliveryHandler{store: store, smtp: smtp, current: current}
}

func (h *LoginCodeDeliveryHandler) delivery() model.LoginCodeDelivery {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.current
}

func (h *LoginCodeDeliveryHandler) InApp() bool {
	return h.delivery().Method == model.CodeByApp
}

func (h *LoginCodeDeliveryHandler) SendCode(ctx context.Context, to, code string) error {
	return h.send(ctx, h.delivery(), to, code)
}

// SendMail sends another email the same way codes go out. An error when codes are handed to the app.
func (h *LoginCodeDeliveryHandler) SendMail(ctx context.Context, to, subject, body string) error {
	switch d := h.delivery(); d.Method {
	case model.CodeByApp:
		return errors.New("no email method is set in the console (System, Login codes)")
	case model.CodeByScript:
		return email.SendByScript(ctx, d.ScriptURL, d.ScriptKey, to, subject, body)
	}
	return h.smtp.Send(ctx, to, subject, body)
}

func (h *LoginCodeDeliveryHandler) send(ctx context.Context, d model.LoginCodeDelivery, to, code string) error {
	if d.Method == model.CodeByScript {
		return email.SendCodeByScript(ctx, d.ScriptURL, d.ScriptKey, to, code)
	}
	return h.smtp.SendCode(ctx, to, code)
}

func (h *LoginCodeDeliveryHandler) Get(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	writeJSON(w, http.StatusOK, h.delivery())
}

// Save applies the new delivery at once.
func (h *LoginCodeDeliveryHandler) Save(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	var d model.LoginCodeDelivery
	if err := decodeJSON(r, &d); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := d.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.store.Save(r.Context(), d); err != nil {
		log.Printf("login code delivery: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to save")
		return
	}
	h.mu.Lock()
	h.current = d
	h.mu.Unlock()
	writeNoContent(w)
}

// Test sends a sample code email with the settings in the request, saved or not, so a method can
// be tried before people depend on it. The reason for a failure goes back to the console.
func (h *LoginCodeDeliveryHandler) Test(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	var req struct {
		model.LoginCodeDelivery
		To string `json:"to"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if _, err := mail.ParseAddress(req.To); err != nil {
		writeError(w, http.StatusBadRequest, "enter the email address to send the test to")
		return
	}
	if err := req.LoginCodeDelivery.Validate(); err != nil || req.Method == model.CodeByApp {
		writeError(w, http.StatusBadRequest, "choose an email method to test")
		return
	}
	if err := h.send(r.Context(), req.LoginCodeDelivery, req.To, "123456"); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeNoContent(w)
}

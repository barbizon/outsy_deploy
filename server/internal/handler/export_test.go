package handler

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
)

// WithTestAdmin adds an admin user to the request context (test-only export).
func WithTestAdmin(r *http.Request) *http.Request {
	user := &model.AdminUser{ID: uuid.New(), Email: "test@admin.com", Name: "Test Admin"}
	ctx := context.WithValue(r.Context(), userContextKey, user)
	return r.WithContext(ctx)
}

// WithTestAppEntity adds an app entity to the request context (test-only export).
func WithTestAppEntity(r *http.Request, entityType string, entityID uuid.UUID) *http.Request {
	ctx := context.WithValue(r.Context(), appEntityContextKey, &AppEntity{Type: entityType, ID: entityID})
	return r.WithContext(ctx)
}

// SendHeldChange sends the spot's waiting change notification now (test-only export).
func (n *Notifications) SendHeldChange(spotID uuid.UUID) { n.flushChange(spotID) }

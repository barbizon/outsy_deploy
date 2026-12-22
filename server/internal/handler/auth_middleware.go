package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type contextKey string

const userContextKey contextKey = "admin_user"
const appEntityContextKey contextKey = "app_entity"

type AppEntity struct {
	Type string
	ID   uuid.UUID
	// Consented: confirmed 18+ and accepted the current Terms.
	Consented bool
}

func RequireAuth(adminRepo repository.AdminUserRepository, appTokenRepo repository.AppTokenRepository, personRepo ...repository.PersonRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Try Bearer token first (app auth)
			if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
				token := strings.TrimPrefix(auth, "Bearer ")
				entityType, entityID, err := appTokenRepo.FindByAppToken(r.Context(), token)
				if err != nil {
					writeError(w, http.StatusUnauthorized, "invalid or expired token")
					return
				}
				consented := false
				// Check if person is locked
				if entityType == "person" && len(personRepo) > 0 {
					person, err := personRepo[0].FindByID(r.Context(), entityID)
					if err != nil {
						writeError(w, http.StatusUnauthorized, "invalid token")
						return
					}
					if person.Locked {
						writeError(w, http.StatusForbidden, "account locked, please contact support")
						return
					}
					consented = person.Adult && person.TermsVersion >= model.TermsVersion
				}
				ctx := context.WithValue(r.Context(), appEntityContextKey, &AppEntity{
					Type: entityType,
					ID:   entityID,

					Consented: consented,
				})
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// Fall back to session cookie (admin auth)
			cookie, err := r.Cookie("session_token")
			if err != nil {
				writeError(w, http.StatusUnauthorized, "authentication required")
				return
			}

			user, err := adminRepo.FindSession(r.Context(), cookie.Value)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "invalid or expired session")
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserFromContext(ctx context.Context) *model.AdminUser {
	user, _ := ctx.Value(userContextKey).(*model.AdminUser)
	return user
}

func AppEntityFromContext(ctx context.Context) *AppEntity {
	entity, _ := ctx.Value(appEntityContextKey).(*AppEntity)
	return entity
}

// IsAdmin returns true if the caller is an admin console user.
func IsAdmin(r *http.Request) bool {
	return UserFromContext(r.Context()) != nil
}

// canModifySpot checks if the caller can modify the given spot.
// Admins can modify any spot. App users can only modify spots they own.
func canModifySpot(r *http.Request, spot *model.Spot) bool {
	if IsAdmin(r) {
		return true
	}
	entity := AppEntityFromContext(r.Context())
	if entity == nil {
		return false
	}
	if entity.Type == "person" && spot.OwnerID != nil && *spot.OwnerID == entity.ID {
		return true
	}
	return false
}

// requireCallerIsPerson checks if the caller is the specified person or an admin.
// Returns false and writes 403 if the check fails.
func requireCallerIsPerson(w http.ResponseWriter, r *http.Request, personID uuid.UUID) bool {
	if IsAdmin(r) {
		return true
	}
	entity := AppEntityFromContext(r.Context())
	if entity != nil && entity.Type == "person" && entity.ID == personID {
		return true
	}
	writeError(w, http.StatusForbidden, "access denied")
	return false
}

// callerPersonID returns the caller's person UUID for ownership-filtered queries.
// Returns nil for admins (no filter = full access).
func callerPersonID(r *http.Request) *uuid.UUID {
	if IsAdmin(r) {
		return nil
	}
	entity := AppEntityFromContext(r.Context())
	if entity != nil && entity.Type == "person" {
		return &entity.ID
	}
	return nil
}

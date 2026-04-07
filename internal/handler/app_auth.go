package handler

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/outsy/server/internal/email"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

const (
	maxOTPAttempts   = 3
	otpBlockDuration = 3 * time.Minute
)

type otpAttempt struct {
	count   int
	firstAt time.Time
}

type otpRateLimiter struct {
	mu       sync.Mutex
	attempts map[string]*otpAttempt // keyed by phone
}

func newOTPRateLimiter() *otpRateLimiter {
	return &otpRateLimiter{attempts: make(map[string]*otpAttempt)}
}

func (rl *otpRateLimiter) reset(phone string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.attempts, phone)
}

// check returns true if the phone is blocked. Otherwise increments the counter.
func (rl *otpRateLimiter) check(phone string) (blocked bool, retryAfter time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	a, ok := rl.attempts[phone]
	if ok && time.Since(a.firstAt) >= otpBlockDuration {
		// Window expired — reset
		delete(rl.attempts, phone)
		ok = false
	}

	if !ok {
		rl.attempts[phone] = &otpAttempt{count: 1, firstAt: time.Now()}
		return false, 0
	}

	if a.count >= maxOTPAttempts {
		remaining := otpBlockDuration - time.Since(a.firstAt)
		return true, remaining
	}

	a.count++
	return false, 0
}

type AppAuthHandler struct {
	spotRepo     repository.SpotRepository
	personRepo    repository.PersonRepository
	appAuth       repository.AppTokenRepository
	email         *email.Sender
	sendLimiter   *otpRateLimiter
	verifyLimiter *otpRateLimiter
}

func NewAppAuthHandler(
	spotRepo repository.SpotRepository,
	personRepo repository.PersonRepository,
	appAuth repository.AppTokenRepository,
	emailSender *email.Sender,
) *AppAuthHandler {
	return &AppAuthHandler{
		spotRepo:     spotRepo,
		personRepo:    personRepo,
		appAuth:       appAuth,
		email:         emailSender,
		sendLimiter:   newOTPRateLimiter(),
		verifyLimiter: newOTPRateLimiter(),
	}
}

func (h *AppAuthHandler) Authenticate(w http.ResponseWriter, r *http.Request) {
	var req model.AppAuthRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Rate limit by phone: max 3 attempts per 2 minutes
	if blocked, _ := h.sendLimiter.check(req.Phone); blocked {
		writeError(w, http.StatusTooManyRequests, "too many attempts, please try again later")
		return
	}

	ctx := r.Context()
	var entityID uuid.UUID
	phoneHash := model.HashPhone(req.Phone)

	if req.Role == "spot" {
		spot, err := h.spotRepo.FindByPhoneAndEmail(ctx, req.Phone, req.Email)
		if err != nil {
			// Not found → register
			id, createErr := h.spotRepo.Create(ctx, model.RegisterSpotRequest{
				Name:  req.Phone,
				Phone: req.Phone,
				Email: req.Email,
			})
			if createErr != nil {
				if strings.Contains(createErr.Error(), "duplicate key") || strings.Contains(createErr.Error(), "unique constraint") {
					writeError(w, http.StatusConflict, "a spot with this phone and email already exists")
					return
				}
				log.Printf("create spot: %v", createErr)
				writeError(w, http.StatusInternalServerError, "failed to register")
				return
			}
			entityID = id
		} else {
			entityID = spot.ID
		}
	} else {
		person, err := h.personRepo.FindByPhoneHashAndEmail(ctx, phoneHash, req.Email)
		if err != nil {
			name := req.Name
			if name == "" {
				name = req.Phone
			}
			id, createErr := h.personRepo.Create(ctx, model.RegisterPersonRequest{
				Name:           name,
				Phone:          req.Phone,
				Email:          req.Email,
				PhoneProtected: req.PhoneProtected,
				HidePhone:      req.HidePhone,
				HideEmail:      req.HideEmail,
			})
			if createErr != nil {
				if strings.Contains(createErr.Error(), "duplicate key") || strings.Contains(createErr.Error(), "unique constraint") {
					writeError(w, http.StatusConflict, "a person with this phone and email already exists")
					return
				}
				log.Printf("create person: %v", createErr)
				writeError(w, http.StatusInternalServerError, "failed to register")
				return
			}
			entityID = id
		} else {
			if person.Locked {
				writeError(w, http.StatusForbidden, "account locked, please contact support")
				return
			}
			entityID = person.ID
		}
	}

	// Generate 6-digit code
	code, err := generateOTPCode()
	if err != nil {
		log.Printf("generate OTP: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to generate code")
		return
	}

	// Bcrypt the code
	hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("bcrypt code: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to generate code")
		return
	}

	// Store hash + expiry
	expiresAt := time.Now().Add(10 * time.Minute)
	if err := h.appAuth.SetVerifyCode(ctx, req.Role, entityID, string(hash), expiresAt); err != nil {
		log.Printf("set verify code: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to store verification code")
		return
	}

	// Send email
	if err := h.email.SendCode(ctx, req.Email, code); err != nil {
		log.Printf("send email to %s: %v", req.Email, err)
		writeError(w, http.StatusInternalServerError, "failed to send verification email")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":    "code_sent",
		"entity_id": entityID.String(),
	})
}

func (h *AppAuthHandler) Verify(w http.ResponseWriter, r *http.Request) {
	var req model.AppVerifyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx := r.Context()
	var entityID uuid.UUID
	phoneHash := model.HashPhone(req.Phone)

	// Look up entity
	if req.Role == "spot" {
		spot, err := h.spotRepo.FindByPhoneAndEmail(ctx, req.Phone, req.Email)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}
		entityID = spot.ID
	} else {
		person, err := h.personRepo.FindByPhoneHashAndEmail(ctx, phoneHash, req.Email)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}
		if person.Locked {
			writeError(w, http.StatusForbidden, "account locked, please contact support")
			return
		}
		entityID = person.ID
	}

	// Get stored code
	hash, expiresAt, err := h.appAuth.GetVerifyCode(ctx, req.Role, entityID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "no pending verification")
		return
	}

	// Check expiry
	if time.Now().After(expiresAt) {
		h.appAuth.ClearVerifyCode(ctx, req.Role, entityID)
		writeError(w, http.StatusUnauthorized, "verification code expired")
		return
	}

	// Rate limit verify attempts by phone
	if blocked, _ := h.verifyLimiter.check(req.Phone); blocked {
		writeError(w, http.StatusTooManyRequests, "too many failed attempts, please try again later")
		return
	}

	// Compare code
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Code)); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid verification code")
		return
	}

	// Reset verify limiter on success
	h.verifyLimiter.reset(req.Phone)

	// Clear verify code
	h.appAuth.ClearVerifyCode(ctx, req.Role, entityID)

	// Generate API token
	token, err := generateAppToken()
	if err != nil {
		log.Printf("generate app token: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	// Store token
	if err := h.appAuth.CreateAppToken(ctx, token, req.Role, entityID); err != nil {
		log.Printf("create app token: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to store token")
		return
	}

	// Activate spot on first verification
	if req.Role == "spot" {
		if err := h.appAuth.ActivateSpot(ctx, entityID); err != nil {
			log.Printf("activate spot: %v", err)
		}
	}

	writeJSON(w, http.StatusOK, model.AppTokenResponse{
		Token:    token,
		EntityID: entityID,
		Role:     req.Role,
	})
}


func generateOTPCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func generateAppToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

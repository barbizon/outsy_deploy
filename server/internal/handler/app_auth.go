package handler

import (
	"context"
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
	attempts map[string]*otpAttempt // keyed by "phone|email"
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

// codeSender delivers one-time codes (satisfied by *LoginCodeDeliveryHandler).
type codeSender interface {
	// InApp: the code is handed to the app in the response and no email is sent.
	InApp() bool
	SendCode(ctx context.Context, to, code string) error
}

type AppAuthHandler struct {
	personRepo repository.PersonRepository
	appAuth    repository.AppTokenRepository
	email      codeSender
	sendLimiter   *otpRateLimiter
	verifyLimiter *otpRateLimiter
	// Safety, when set, checks the names.
	Safety *Safety
}

func NewAppAuthHandler(
	personRepo repository.PersonRepository,
	appAuth repository.AppTokenRepository,
	emailSender codeSender,
) *AppAuthHandler {
	return &AppAuthHandler{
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

	phone, err := model.NormalizePhone(req.Phone)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid phone number")
		return
	}

	// Rate limit per account (phone + email): max 3 attempts per 2 minutes
	limitKey := phone + "|" + strings.ToLower(strings.TrimSpace(req.Email))
	if blocked, _ := h.sendLimiter.check(limitKey); blocked {
		writeError(w, http.StatusTooManyRequests, "too many attempts, please try again later")
		return
	}

	ctx := r.Context()
	var entityID uuid.UUID

	persons, err := findPersonsByPhone(ctx, h.personRepo, req.Phone, phone)
	if err != nil {
		log.Printf("find person by phone: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to look up account")
		return
	}
	// A person is identified by phone + email together: the same phone with another email
	// is a separate account, so a stranger using your phone never receives your codes.
	switch person := personWithEmail(persons, req.Email); {
	case person == nil:
		if req.BirthDate != "" && refuseMinor(w, req.BirthDate) {
			return
		}
		found, ok := h.Safety.checkWords(w, r, req.Name)
		if !ok {
			return
		}
		name := req.Name
		if name == "" {
			name = phone
		}
		id, createErr := h.personRepo.Create(ctx, model.RegisterPersonRequest{
			Name:           name,
			Phone:          phone,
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
		h.Safety.noteText(ctx, found, "New name: "+name, nil, &id)
		if req.BirthDate != "" && req.TermsVersion >= model.TermsVersion {
			if err := h.personRepo.SetConsent(ctx, id, req.TermsVersion); err != nil {
				log.Printf("%v", err) // the app asks again after sign-in
			}
		}
	default:
		if person.Locked {
			writeError(w, http.StatusForbidden, "account locked, please contact support")
			return
		}
		entityID = person.ID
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

	if h.email.InApp() {
		writeJSON(w, http.StatusOK, map[string]string{
			"status":    "code_sent",
			"entity_id": entityID.String(),
			"code":      code,
		})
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

	// Look up entity
	phone, err := model.NormalizePhone(req.Phone)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	persons, err := findPersonsByPhone(ctx, h.personRepo, req.Phone, phone)
	person := personWithEmail(persons, req.Email)
	if err != nil || person == nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if person.Locked {
		writeError(w, http.StatusForbidden, "account locked, please contact support")
		return
	}
	entityID := person.ID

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

	// Rate limit verify attempts per account (phone + email)
	limitKey := phone + "|" + strings.ToLower(strings.TrimSpace(req.Email))
	if blocked, _ := h.verifyLimiter.check(limitKey); blocked {
		writeError(w, http.StatusTooManyRequests, "too many failed attempts, please try again later")
		return
	}

	// Compare code
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Code)); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid verification code")
		return
	}

	// Reset verify limiter on success
	h.verifyLimiter.reset(limitKey)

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

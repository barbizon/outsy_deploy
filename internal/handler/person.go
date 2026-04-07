package handler

import (
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type PersonHandler struct {
	repo      repository.PersonRepository
	spotRepo repository.SpotRepository
}

func NewPersonHandler(repo repository.PersonRepository, spotRepo ...repository.SpotRepository) *PersonHandler {
	h := &PersonHandler{repo: repo}
	if len(spotRepo) > 0 {
		h.spotRepo = spotRepo[0]
	}
	return h
}

func (h *PersonHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterPersonRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.repo.Create(r.Context(), req)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			writeError(w, http.StatusConflict, "a person with this phone and email already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to register person")
		return
	}

	writeJSON(w, http.StatusCreated, model.IDResponse{ID: id})
}

func (h *PersonHandler) Get(w http.ResponseWriter, r *http.Request) {
	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}

	person, err := h.repo.FindByID(r.Context(), personID)
	if err != nil {
		writeError(w, http.StatusNotFound, "person not found")
		return
	}

	writeJSON(w, http.StatusOK, person)
}

func (h *PersonHandler) Update(w http.ResponseWriter, r *http.Request) {
	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}
	if !requireCallerIsPerson(w, r, personID) {
		return
	}

	var req model.UpdatePersonRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Fetch current person to signalle protection logic
	existing, err := h.repo.FindByID(r.Context(), personID)
	if err != nil {
		writeError(w, http.StatusNotFound, "person not found")
		return
	}

	if req.PhoneProtected {
		// Use existing phone for hash computation if none provided
		if req.Phone == "" && existing.Phone != "" {
			req.Phone = existing.Phone
		}
		req.HidePhone = true
	} else if existing.PhoneProtected && !req.PhoneProtected {
		// Switching from protected to unprotected requires phone
		if req.Phone == "" {
			// Stay protected — user must use UnprotectPhone endpoint or the lock icon
			req.PhoneProtected = true
			req.Phone = existing.Phone // will be "" but hash stays
			req.HidePhone = true
		}
	}

	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.repo.Update(r.Context(), personID, req); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update person")
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *PersonHandler) Lookup(w http.ResponseWriter, r *http.Request) {
	phone := r.URL.Query().Get("phone")
	email := r.URL.Query().Get("email")
	if phone == "" || email == "" {
		writeError(w, http.StatusBadRequest, "phone and email are required")
		return
	}

	phoneHash := model.HashPhone(phone)
	person, err := h.repo.FindByPhoneHashAndEmail(r.Context(), phoneHash, email)
	if err != nil {
		writeError(w, http.StatusNotFound, "person not found")
		return
	}

	writeJSON(w, http.StatusOK, person)
}

func (h *PersonHandler) List(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	filter := model.NewPersonFilter(r)

	persons, total, err := h.repo.List(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list persons")
		return
	}

	writeJSON(w, http.StatusOK, model.PaginatedPersonList{
		Persons:  persons,
		Total:    total,
		Page:     filter.GetPage(),
		PageSize: filter.GetPageSize(),
	})
}

// UnprotectPhone verifies the provided phone matches the stored hash,
// then restores the plaintext phone and disables protection.
func (h *PersonHandler) UnprotectPhone(w http.ResponseWriter, r *http.Request) {
	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}
	if !requireCallerIsPerson(w, r, personID) {
		return
	}

	var req struct {
		Phone string `json:"phone"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Phone) == "" {
		writeError(w, http.StatusBadRequest, "phone is required")
		return
	}

	ctx := r.Context()
	person, err := h.repo.FindByID(ctx, personID)
	if err != nil {
		writeError(w, http.StatusNotFound, "person not found")
		return
	}

	if !person.PhoneProtected {
		writeError(w, http.StatusBadRequest, "phone is not protected")
		return
	}

	// Verify phone matches stored hash
	phoneHash := model.HashPhone(req.Phone)
	// We need to look up by hash+email to confirm match
	found, err := h.repo.FindByPhoneHashAndEmail(ctx, phoneHash, person.Email)
	if err != nil || found.ID != personID {
		writeError(w, http.StatusUnauthorized, "phone does not match")
		return
	}

	// Restore plaintext phone and disable protection
	updateReq := model.UpdatePersonRequest{
		Name:           person.Name,
		Phone:          req.Phone,
		Email:          person.Email,
		HidePhone:      person.HidePhone,
		HideEmail:      person.HideEmail,
		PhoneProtected: false,
	}
	if err := h.repo.Update(ctx, personID, updateReq); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to unprotect phone")
		return
	}

	w.WriteHeader(http.StatusOK)
}

// ListActivities returns all activities (spots) owned by a person.
func (h *PersonHandler) ListActivities(w http.ResponseWriter, r *http.Request) {
	if h.spotRepo == nil {
		writeError(w, http.StatusInternalServerError, "activities not configured")
		return
	}

	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}
	if !requireCallerIsPerson(w, r, personID) {
		return
	}

	archived := r.URL.Query().Get("archived") == "true"

	spots, err := h.spotRepo.FindByOwner(r.Context(), personID, archived)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list activities")
		return
	}

	writeJSON(w, http.StatusOK, spots)
}

// CreateActivity creates a new activity (spot) owned by a person.
func (h *PersonHandler) CreateActivity(w http.ResponseWriter, r *http.Request) {
	if h.spotRepo == nil {
		writeError(w, http.StatusInternalServerError, "activities not configured")
		return
	}

	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}
	if !requireCallerIsPerson(w, r, personID) {
		return
	}

	var req model.CreateActivityRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Get person data to copy name/phone/email
	person, err := h.repo.FindByID(r.Context(), personID)
	if err != nil {
		writeError(w, http.StatusNotFound, "person not found")
		return
	}

	name := person.Name
	if name == "" {
		name = person.Phone
	}

	spotReq := model.RegisterSpotRequest{
		Name:         name,
		Phone:        person.Phone,
		Email:        person.Email,
		Title:        req.Title,
		Message:      req.Message,
		WorkingHours: req.WorkingHours,
		OwnerID:      personID,
		ActivityType: req.ActivityType,
		EventStart:   req.EventStart,
		EventEnd:     req.EventEnd,
	}

	id, err := h.spotRepo.Create(r.Context(), spotReq)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create activity")
		return
	}

	writeJSON(w, http.StatusCreated, model.IDResponse{ID: id})
}

// SetLocked locks or unlocks a person account.
func (h *PersonHandler) SetLocked(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}

	var req struct {
		Locked bool `json:"locked"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.repo.SetLocked(r.Context(), personID, req.Locked); err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, "person not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update lock status")
		return
	}

	w.WriteHeader(http.StatusOK)
}

// ArchiveActivity archives an activity (spot) owned by a person.
func (h *PersonHandler) ArchiveActivity(w http.ResponseWriter, r *http.Request) {
	if h.spotRepo == nil {
		writeError(w, http.StatusInternalServerError, "activities not configured")
		return
	}

	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}
	if !requireCallerIsPerson(w, r, personID) {
		return
	}

	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity ID")
		return
	}

	// Verify the spot is owned by this person
	spot, err := h.spotRepo.FindByID(r.Context(), spotID)
	if err != nil {
		writeError(w, http.StatusNotFound, "activity not found")
		return
	}
	if spot.OwnerID == nil || *spot.OwnerID != personID {
		if !IsAdmin(r) {
			writeError(w, http.StatusForbidden, "access denied")
			return
		}
	}

	if err := h.spotRepo.Archive(r.Context(), spotID); err != nil {
		log.Printf("archive activity error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to archive activity")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

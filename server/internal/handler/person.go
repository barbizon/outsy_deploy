package handler

import (
	"os"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/filestore"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type PersonHandler struct {
	repo      repository.PersonRepository
	spotRepo repository.SpotRepository
	files     *filestore.Store
	// Notify, when set, invites circle members to a new spot and tells people going when it is cancelled.
	Notify *Notifications
	// Safety, when set, checks new spots and names.
	Safety *Safety
}

func NewPersonHandler(repo repository.PersonRepository, files *filestore.Store, spotRepo ...repository.SpotRepository) *PersonHandler {
	h := &PersonHandler{repo: repo, files: files}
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

	phone, err := model.NormalizePhone(req.Phone)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid phone number")
		return
	}
	req.Phone = phone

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

	// The record holds the phone and email, so only its owner and admins read it.
	if !requireCallerIsPerson(w, r, personID) {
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

	if req.Name != existing.Name {
		found, ok := h.Safety.checkWords(w, r, req.Name)
		if !ok {
			return
		}
		h.Safety.noteText(r.Context(), found, "New name: "+req.Name, nil, &personID)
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

	if req.Phone != "" {
		phone, err := model.NormalizePhone(req.Phone)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid phone number")
			return
		}
		req.Phone = phone
	}

	// Only admins may change user_type
	if !IsAdmin(r) {
		req.UserType = nil
	}

	if err := h.repo.Update(r.Context(), personID, req); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update person")
		return
	}

	writeNoContent(w)
}

func (h *PersonHandler) Lookup(w http.ResponseWriter, r *http.Request) {
	phone := r.URL.Query().Get("phone")
	email := r.URL.Query().Get("email")
	if phone == "" || email == "" {
		writeError(w, http.StatusBadRequest, "phone and email are required")
		return
	}

	normalized, err := model.NormalizePhone(phone)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid phone number")
		return
	}
	persons, err := findPersonsByPhone(r.Context(), h.repo, phone, normalized)
	person := personWithEmail(persons, email)
	if err != nil || person == nil {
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

	writeJSON(w, http.StatusOK, model.OKPagedResponse(persons, total, filter.GetPage(), filter.GetPageSize()))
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
	normalized, err := model.NormalizePhone(req.Phone)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid phone number")
		return
	}
	persons, err := findPersonsByPhone(ctx, h.repo, req.Phone, normalized)
	if err != nil || personWithEmail(persons, person.Email) == nil || personWithEmail(persons, person.Email).ID != personID {
		writeError(w, http.StatusUnauthorized, "phone does not match")
		return
	}

	// Restore plaintext phone and disable protection
	updateReq := model.UpdatePersonRequest{
		Name:           person.Name,
		Phone:          normalized,
		Email:          person.Email,
		HidePhone:      person.HidePhone,
		HideEmail:      person.HideEmail,
		PhoneProtected: false,
	}
	if err := h.repo.Update(ctx, personID, updateReq); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to unprotect phone")
		return
	}

	writeNoContent(w)
}

// ListActivities returns active (non-expired, non-undropped) spots owned by a person.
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

	spots, err := h.spotRepo.FindByOwner(r.Context(), personID)
	if err != nil {
		log.Printf("FindByOwner error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list activities")
		return
	}

	writeJSON(w, http.StatusOK, spots)
}

// ListActivityHistory returns undropped and expired spots owned by a person.
func (h *PersonHandler) ListActivityHistory(w http.ResponseWriter, r *http.Request) {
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

	spots, err := h.spotRepo.FindHistory(r.Context(), personID)
	if err != nil {
		log.Printf("FindHistory error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list history")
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

	found, ok := h.Safety.checkPost(w, r, req.Title, req.Message)
	if !ok {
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
		Categories:   req.Categories,
		WorkingHours: req.WorkingHours,
		OwnerID:      personID,
		ActivityType: req.ActivityType,
		EventStart:   req.EventStart,
		EventEnd:     req.EventEnd,
		IsPrivate:    req.IsPrivate,
		CircleIDs:    req.CircleIDs,
		Held:         found != "",
	}

	id, err := h.spotRepo.Create(r.Context(), spotReq)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create activity")
		return
	}
	if spotReq.Held {
		h.Safety.heldForReview(r.Context(), id, found)
	} else {
		h.Notify.SpotDropped(&model.Spot{ID: id, OwnerID: &personID, Name: name, Title: req.Title, EventStart: req.EventStart}, req.CircleIDs)
	}

	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "held": spotReq.Held})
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

	writeNoContent(w)
}

// UndropActivity marks an activity (spot) as undropped, moving it to history.
func (h *PersonHandler) UndropActivity(w http.ResponseWriter, r *http.Request) {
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

	h.Notify.SpotCancelled(spot)
	if err := h.spotRepo.Undrop(r.Context(), spotID); err != nil {
		log.Printf("undrop activity error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to undrop activity")
		return
	}

	writeNoContent(w)
}

// ListUserTypes returns all available user subscription tiers.
func (h *PersonHandler) ListUserTypes(w http.ResponseWriter, r *http.Request) {
	types, err := h.repo.GetUserTypes(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list user types")
		return
	}

	writeJSON(w, http.StatusOK, types)
}

// CreateUserType creates a new user subscription tier.
func (h *PersonHandler) CreateUserType(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	var req model.CreateUserTypeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.repo.CreateUserType(r.Context(), req); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create user type")
		return
	}

	writeNoContent(w)
}

// UpdateUserType updates an existing user subscription tier.
func (h *PersonHandler) UpdateUserType(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	idStr := chi.URLParam(r, "id")
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		writeError(w, http.StatusBadRequest, "invalid user type ID")
		return
	}

	var req model.UpdateUserTypeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.repo.UpdateUserType(r.Context(), id, req); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update user type")
		return
	}

	writeNoContent(w)
}

// ListBusinessServices returns all available business services.
func (h *PersonHandler) ListBusinessServices(w http.ResponseWriter, r *http.Request) {
	services, err := h.repo.ListBusinessServices(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list business services")
		return
	}

	writeJSON(w, http.StatusOK, services)
}

// CreateBusinessService creates a new business service.
func (h *PersonHandler) CreateBusinessService(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	var req model.CreateBusinessServiceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.repo.CreateBusinessService(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create business service")
		return
	}

	writeJSON(w, http.StatusCreated, model.IntIDResponse{ID: id})
}

// UpdateBusinessService updates an existing business service.
func (h *PersonHandler) UpdateBusinessService(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	idStr := chi.URLParam(r, "id")
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		writeError(w, http.StatusBadRequest, "invalid service ID")
		return
	}

	var req model.UpdateBusinessServiceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.repo.UpdateBusinessService(r.Context(), id, req); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update business service")
		return
	}

	writeNoContent(w)
}

// DeleteBusinessService deletes a business service.
func (h *PersonHandler) DeleteBusinessService(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	idStr := chi.URLParam(r, "id")
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		writeError(w, http.StatusBadRequest, "invalid service ID")
		return
	}

	if err := h.repo.DeleteBusinessService(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete business service")
		return
	}

	writeNoContent(w)
}

// ListUserServices returns the service configurations for a specific user.
func (h *PersonHandler) ListUserServices(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	userID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	services, err := h.repo.ListUserServices(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list user services")
		return
	}

	writeJSON(w, http.StatusOK, services)
}

// UpsertUserService creates or updates a user's service configuration.
func (h *PersonHandler) UpsertUserService(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	userID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	serviceIDStr := chi.URLParam(r, "serviceId")
	var serviceID int
	if _, err := fmt.Sscanf(serviceIDStr, "%d", &serviceID); err != nil {
		writeError(w, http.StatusBadRequest, "invalid service id")
		return
	}

	var req model.UpdateUserServiceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.repo.UpsertUserService(r.Context(), userID, serviceID, req); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save user service")
		return
	}

	writeNoContent(w)
}

func (h *PersonHandler) ListUserServiceInstances(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	userID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	instances, err := h.repo.ListUserServiceInstances(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list user service instances")
		return
	}

	writeJSON(w, http.StatusOK, instances)
}

func (h *PersonHandler) CreateUserServiceInstance(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	userID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var req model.CreateUserServiceInstanceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.repo.CreateUserServiceInstance(r.Context(), userID, req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create user service instance")
		return
	}

	writeJSON(w, http.StatusCreated, model.IDResponse{ID: id})
}

func (h *PersonHandler) UpdateUserServiceInstance(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	userID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	instanceID, err := uuid.Parse(chi.URLParam(r, "instanceId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid instance id")
		return
	}

	var req model.UpdateUserServiceInstanceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Fetch old instance to check for file changes
	oldInstance, err := h.repo.GetUserServiceInstance(r.Context(), userID, instanceID)
	if err == nil {
		oldConfig, _ := oldInstance.UserConfig.(map[string]any)
		newConfig, _ := req.UserConfig.(map[string]any)
		if oldConfig != nil && newConfig != nil {
			oldURL, _ := oldConfig["marker_url"].(string)
			newURL, _ := newConfig["marker_url"].(string)
			if oldURL != "" && oldURL != newURL {
				h.deleteServiceInstanceFile(oldURL)
			}
		}
	}

	if err := h.repo.UpdateUserServiceInstance(r.Context(), userID, instanceID, req); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update user service instance")
		return
	}

	writeNoContent(w)
}

func (h *PersonHandler) deleteServiceInstanceFile(url string) {
	if url == "" || h.files == nil {
		return
	}
	// URL is like /files/users/UUID/timestamp-custom-icon.png
	// Subpath should be users/UUID/timestamp-custom-icon.png
	subpath := strings.TrimPrefix(url, "/files/")
	if subpath == url {
		return // Not a /files/ URL
	}
	if err := h.files.DeleteFile(subpath); err != nil {
		log.Printf("failed to delete old service icon %s: %v", subpath, err)
	}
}

func (h *PersonHandler) DeleteUserServiceInstance(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	userID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	instanceID, err := uuid.Parse(chi.URLParam(r, "instanceId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid instance id")
		return
	}

	// Fetch old instance to delete file
	oldInstance, err := h.repo.GetUserServiceInstance(r.Context(), userID, instanceID)
	if err == nil {
		if config, ok := oldInstance.UserConfig.(map[string]any); ok {
			if url, ok := config["marker_url"].(string); ok && url != "" {
				h.deleteServiceInstanceFile(url)
			}
		}
	}

	if err := h.repo.DeleteUserServiceInstance(r.Context(), userID, instanceID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete user service instance")
		return
	}

	writeNoContent(w)
}

// DeleteAccount permanently deletes the caller's own account and everything they created.
func (h *PersonHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}
	if !requireCallerIsPerson(w, r, personID) {
		return
	}

	photos, err := h.repo.DeleteAccount(r.Context(), personID)
	if err != nil {
		log.Printf("delete account error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to delete account")
		return
	}
	// The account is gone; remove its photo files too so they can't be opened by URL.
	if h.files != nil {
		for _, p := range photos {
			if err := h.files.DeleteURL(p); err != nil && !os.IsNotExist(err) {
				log.Printf("delete account photo %s: %v", p, err)
			}
		}
	}

	writeNoContent(w)
}

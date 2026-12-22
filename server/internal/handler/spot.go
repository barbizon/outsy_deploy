package handler

import (
	"math"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type SpotHandler struct {
	repo repository.SpotRepository
	// Notify, when set, tells people going to a spot that it changed.
	Notify *Notifications
	// Safety, when set, checks the texts.
	Safety *Safety
}

func NewSpotHandler(repo repository.SpotRepository) *SpotHandler {
	return &SpotHandler{repo: repo}
}

func (h *SpotHandler) Get(w http.ResponseWriter, r *http.Request) {
	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid spot ID")
		return
	}

	spot, err := h.repo.FindByID(r.Context(), spotID)
	if err != nil {
		writeError(w, http.StatusNotFound, "spot not found")
		return
	}
	if !callerCanSeeSpot(r, h.repo, spotID) {
		writeError(w, http.StatusNotFound, "spot not found")
		return
	}
	// The host's contacts are for the host and admins only.
	if !canModifySpot(r, spot) {
		spot.Phone = model.MaskPhone(spot.Phone)
		spot.Email = model.MaskEmail(spot.Email)
	}

	writeJSON(w, http.StatusOK, spot)
}

func (h *SpotHandler) Update(w http.ResponseWriter, r *http.Request) {
	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid spot ID")
		return
	}

	spot, err := h.repo.FindByID(r.Context(), spotID)
	if err != nil {
		writeError(w, http.StatusNotFound, "spot not found")
		return
	}
	if !canModifySpot(r, spot) {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	var req model.UpdateSpotRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Only changed texts are checked, so a spot the team approved can still move its time.
	found, ok := "", true
	if req.Title != spot.Title || req.Message != spot.Message {
		if found, ok = h.Safety.checkPost(w, r, req.Title, req.Message); !ok {
			return
		}
	}
	if found != "" {
		if err := h.Safety.store.HoldSpot(r.Context(), spotID); err != nil {
			log.Printf("hold spot error: %v", err)
			writeError(w, http.StatusInternalServerError, "failed to update spot")
			return
		}
	}

	if err := h.repo.Update(r.Context(), spotID, req); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update spot")
		return
	}
	if found != "" {
		h.Safety.heldForReview(r.Context(), spotID, found)
	}
	if spot.EventStart != nil && req.EventStart != nil {
		if start, err := time.Parse(time.RFC3339, *req.EventStart); err == nil && !start.Equal(*spot.EventStart) {
			h.Notify.SpotTimeChanged(spot, start)
		}
	}

	writeNoContent(w)
}

func (h *SpotHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid spot ID")
		return
	}

	spot, err := h.repo.FindByID(r.Context(), spotID)
	if err != nil {
		writeError(w, http.StatusNotFound, "spot not found")
		return
	}
	if !canModifySpot(r, spot) {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	var req model.UpdateStatusRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.repo.UpdateStatus(r.Context(), spotID, req.Active); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update status")
		return
	}

	writeNoContent(w)
}

// SetNote saves the host's note to everyone coming and tells them.
func (h *SpotHandler) SetNote(w http.ResponseWriter, r *http.Request) {
	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid spot ID")
		return
	}
	spot, err := h.repo.FindByID(r.Context(), spotID)
	if err != nil {
		writeError(w, http.StatusNotFound, "spot not found")
		return
	}
	if !canModifySpot(r, spot) {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}
	var req model.NoteRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	note := strings.TrimSpace(req.Text)
	// The note goes straight to people's phones, so what would need a review is not taken at all.
	found, ok := h.Safety.checkPost(w, r, note)
	if !ok {
		return
	}
	if found != "" {
		writeRefused(w)
		return
	}
	if err := h.repo.SetHostNote(r.Context(), spotID, note); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save the note")
		return
	}
	if note != "" && note != spot.HostNote {
		h.Notify.SpotNote(spot, note)
	}
	writeNoContent(w)
}

func (h *SpotHandler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid spot ID")
		return
	}

	spot, err := h.repo.FindByID(r.Context(), spotID)
	if err != nil {
		writeError(w, http.StatusNotFound, "spot not found")
		return
	}
	if !canModifySpot(r, spot) {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	var req model.UpdateLocationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.repo.UpdateLocation(r.Context(), spotID, req.Lat, req.Lng, req.LocationName); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update location")
		return
	}
	if spot.Lat == nil && spot.Held {
		// Announced once the team approves it.
	} else if spot.Lat == nil {
		h.Notify.SpotPlaced(spot, req.Lat, req.Lng)
	} else if math.Abs(*spot.Lat-req.Lat) > 1e-5 || math.Abs(*spot.Lng-req.Lng) > 1e-5 {
		// The app sends the place with every edit; only a real move (over a metre) is news.
		h.Notify.SpotMoved(spot, req.LocationName)
	}

	writeNoContent(w)
}

func (h *SpotHandler) FindNearby(w http.ResponseWriter, r *http.Request) {
	lat, errLat := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, errLng := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	radius, errR := strconv.ParseFloat(r.URL.Query().Get("radius"), 64)
	if errLat != nil || errLng != nil || errR != nil {
		writeError(w, http.StatusBadRequest, "lat, lng, and radius are required (float)")
		return
	}
	if err := model.ValidateCoordinates(lat, lng); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Optional filters
	q := r.URL.Query().Get("q")
	log.Printf("FindNearby: lat=%s, lng=%s, radius=%s, q=%q", r.URL.Query().Get("lat"), r.URL.Query().Get("lng"), r.URL.Query().Get("radius"), q)
	var activeFilter *bool
	if v := r.URL.Query().Get("active"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			writeError(w, http.StatusBadRequest, "active must be true or false")
			return
		}
		activeFilter = &b
	}

	// Optional exclude_owner filter
	var excludeOwner *uuid.UUID
	if v := r.URL.Query().Get("exclude_owner"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			excludeOwner = &id
		}
	}

	// Pagination defaults
	page := 1
	pageSize := 20
	if v := r.URL.Query().Get("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			page = p
		}
	}
	if v := r.URL.Query().Get("page_size"); v != "" {
		if ps, err := strconv.Atoi(v); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	spots, total, err := h.repo.FindNearby(r.Context(), lat, lng, radius, q, activeFilter, page, pageSize, excludeOwner, h.getPersonID(r))
	log.Printf("FindNearby: lat=%f, lng=%f, radius=%f, q=%q, active=%v, count=%d", lat, lng, radius, q, activeFilter != nil && *activeFilter, len(spots))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to find nearby spots")
		return
	}

	writeJSON(w, http.StatusOK, model.OKPagedResponse(spots, total, page, pageSize))
}

func (h *SpotHandler) List(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	q := r.URL.Query().Get("q")
	state := r.URL.Query().Get("state")

	page := 1
	pageSize := 20
	if v := r.URL.Query().Get("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			page = p
		}
	}
	if v := r.URL.Query().Get("page_size"); v != "" {
		if ps, err := strconv.Atoi(v); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	spots, total, err := h.repo.List(r.Context(), q, state, page, pageSize, h.getPersonID(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list spots")
		return
	}

	writeJSON(w, http.StatusOK, model.OKPagedResponse(spots, total, page, pageSize))
}

func (h *SpotHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid spot ID")
		return
	}

	if err := h.repo.Delete(r.Context(), spotID); err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, "spot not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete spot")
		return
	}

	writeNoContent(w)
}

func (h *SpotHandler) BulkDelete(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	var req model.BulkDeleteSpotsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(req.IDs) == 0 {
		writeNoContent(w)
		return
	}

	if err := h.repo.BulkDelete(r.Context(), req.IDs); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to bulk delete spots")
		return
	}

	writeNoContent(w)
}

// callerCanSeeSpot applies the map's visibility rule to one spot; admins see every spot.
func callerCanSeeSpot(r *http.Request, spots repository.SpotRepository, spotID uuid.UUID) bool {
	if IsAdmin(r) {
		return true
	}
	me := callerPersonID(r)
	if me == nil {
		return false
	}
	ok, err := spots.CanSee(r.Context(), spotID, *me)
	if err != nil {
		log.Printf("can see spot error: %v", err)
	}
	return ok
}

func (h *SpotHandler) getPersonID(r *http.Request) *uuid.UUID {
	if IsAdmin(r) {
		if v := r.URL.Query().Get("acting_as"); v != "" {
			if id, err := uuid.Parse(v); err == nil {
				return &id
			}
		}
		return nil
	}
	return callerPersonID(r)
}

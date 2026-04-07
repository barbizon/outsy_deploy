package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type SpotHandler struct {
	repo repository.SpotRepository
}

func NewSpotHandler(repo repository.SpotRepository) *SpotHandler {
	return &SpotHandler{repo: repo}
}

func (h *SpotHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterSpotRequest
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
			writeError(w, http.StatusConflict, "a spot with this phone and email already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to register spot")
		return
	}

	writeJSON(w, http.StatusCreated, model.IDResponse{ID: id})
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

	writeJSON(w, http.StatusOK, spot)
}

func (h *SpotHandler) Lookup(w http.ResponseWriter, r *http.Request) {
	phone := r.URL.Query().Get("phone")
	email := r.URL.Query().Get("email")
	if phone == "" || email == "" {
		writeError(w, http.StatusBadRequest, "phone and email are required")
		return
	}

	spot, err := h.repo.FindByPhoneAndEmail(r.Context(), phone, email)
	if err != nil {
		writeError(w, http.StatusNotFound, "spot not found")
		return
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

	if err := h.repo.Update(r.Context(), spotID, req); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update spot")
		return
	}

	w.WriteHeader(http.StatusOK)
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

	w.WriteHeader(http.StatusOK)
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

	if err := h.repo.UpdateLocation(r.Context(), spotID, req.Lat, req.Lng); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update location")
		return
	}

	w.WriteHeader(http.StatusOK)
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

	// Optional active filter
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

	spots, total, err := h.repo.FindNearby(r.Context(), lat, lng, radius, activeFilter, page, pageSize, excludeOwner)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to find nearby spots")
		return
	}

	writeJSON(w, http.StatusOK, model.PaginatedSpots{
		Spots:   spots,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *SpotHandler) List(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	q := r.URL.Query().Get("q")

	var activeFilter *bool
	if v := r.URL.Query().Get("active"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			writeError(w, http.StatusBadRequest, "active must be true or false")
			return
		}
		activeFilter = &b
	}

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

	spots, total, err := h.repo.List(r.Context(), q, activeFilter, page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list spots")
		return
	}

	writeJSON(w, http.StatusOK, model.PaginatedSpotList{
		Spots:   spots,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}



package handler

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type SignalHandler struct {
	repo      repository.SignalRepository
	spotRepo repository.SpotRepository
}

func NewSignalHandler(repo repository.SignalRepository, spotRepo ...repository.SpotRepository) *SignalHandler {
	h := &SignalHandler{repo: repo}
	if len(spotRepo) > 0 {
		h.spotRepo = spotRepo[0]
	}
	return h
}

func (h *SignalHandler) RaiseSignal(w http.ResponseWriter, r *http.Request) {
	var req model.RaiseSignalRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Verify the caller is the person specified in the request
	if !requireCallerIsPerson(w, r, req.PersonID) {
		return
	}

	// Fetch spot before validation to signalle static activity override
	if h.spotRepo != nil {
		spot, err := h.spotRepo.FindByID(r.Context(), req.SpotID)
		if err == nil && spot != nil {
			if spot.OwnerID != nil && *spot.OwnerID == req.PersonID {
				writeError(w, http.StatusForbidden, "cannot interact with your own activity")
				return
			}
			// For static activities, force a 24h duration and clear schedule fields
			if spot.ActivityType == "static" {
				req.DurationMinutes = 1440
				req.ScheduleDate = nil
				req.ScheduleEndDate = nil
				req.ScheduleStart = nil
				req.ScheduleEnd = nil
			}
		}
	}

	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.repo.Create(r.Context(), req)
	if err != nil {
		log.Printf("raise signal error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to raise signal")
		return
	}

	writeJSON(w, http.StatusCreated, model.IDResponse{ID: id})
}

func (h *SignalHandler) FindBySpot(w http.ResponseWriter, r *http.Request) {
	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid spot ID")
		return
	}

	signals, err := h.repo.FindBySpot(r.Context(), spotID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to find signals for spot")
		return
	}

	writeJSON(w, http.StatusOK, signals)
}

func (h *SignalHandler) CancelSignal(w http.ResponseWriter, r *http.Request) {
	signalID, err := uuid.Parse(chi.URLParam(r, "signalId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid signal ID")
		return
	}

	if err := h.repo.Cancel(r.Context(), signalID, callerPersonID(r)); err != nil {
		log.Printf("cancel signal error: %v", err)
		writeError(w, http.StatusNotFound, "signal not found or already cancelled")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SignalHandler) FindByPerson(w http.ResponseWriter, r *http.Request) {
	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}
	if !requireCallerIsPerson(w, r, personID) {
		return
	}

	signals, err := h.repo.FindByPerson(r.Context(), personID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to find signals for person")
		return
	}

	writeJSON(w, http.StatusOK, signals)
}

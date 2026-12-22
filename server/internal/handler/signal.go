package handler

import (
	"log"
	"strconv"
	"strings"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type SignalHandler struct {
	repo      repository.SignalRepository
	spotRepo repository.SpotRepository
	// Notify, when set, tells the host about new pulses.
	Notify *Notifications
	Blocks BlockStore
	// Safety, when set, checks the messages.
	Safety *Safety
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

	// Fetch spot to validate ownership and set expiry
	var raisedOn *model.Spot
	if h.spotRepo != nil {
		spot, err := h.spotRepo.FindByID(r.Context(), req.SpotID)
		if err == nil && spot != nil {
			raisedOn = spot
			if spot.OwnerID != nil && *spot.OwnerID == req.PersonID {
				writeError(w, http.StatusForbidden, "cannot interact with your own activity")
				return
			}
			if partedFromOwner(r, h.Blocks, spot) || !callerCanSeeSpot(r, h.spotRepo, req.SpotID) {
				writeError(w, http.StatusNotFound, "spot not found")
				return
			}
			// Use spot's event_end as expiry; fall back to 24h from now
			if spot.EventEnd != nil {
				req.ExpiresAt = spot.EventEnd
			} else {
				t := time.Now().UTC().Add(24 * time.Hour)
				req.ExpiresAt = &t
			}
		}
	}
	if req.ExpiresAt == nil {
		t := time.Now().UTC().Add(24 * time.Hour)
		req.ExpiresAt = &t
	}

	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	found, ok := h.Safety.checkWords(w, r, req.Message)
	if !ok {
		return
	}

	id, err := h.repo.Create(r.Context(), req)
	if err != nil {
		log.Printf("raise signal error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to raise signal")
		return
	}
	h.Safety.noteText(r.Context(), found, "Message to the host: "+req.Message, nil, &req.PersonID)
	if raisedOn != nil {
		h.Notify.PulseRaised(raisedOn, req.PersonID, req.PulseType, strings.TrimSpace(req.Message))
	}

	writeJSON(w, http.StatusCreated, model.IDResponse{ID: id})
}

func (h *SignalHandler) FindBySpot(w http.ResponseWriter, r *http.Request) {
	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid spot ID")
		return
	}

	// Who sent which pulse (names, phones, messages) is for the spot's owner only;
	// everyone else gets the anonymous counts from /signals/summary.
	spot, err := h.spotRepo.FindByID(r.Context(), spotID)
	if err != nil {
		writeError(w, http.StatusNotFound, "spot not found")
		return
	}
	if !canModifySpot(r, spot) {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	signals, err := h.repo.FindBySpot(r.Context(), spotID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to find signals for spot")
		return
	}

	writeJSON(w, http.StatusOK, signals)
}

// List is the admin list of pulses, newest first; spot_id narrows it to one spot, state to spots in that state.
func (h *SignalHandler) List(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	var spotID *uuid.UUID
	if v := r.URL.Query().Get("spot_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid spot ID")
			return
		}
		spotID = &id
	}
	page, pageSize := 1, 20
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 0 {
		page = p
	}
	if ps, err := strconv.Atoi(r.URL.Query().Get("page_size")); err == nil && ps > 0 && ps <= 100 {
		pageSize = ps
	}

	signals, total, err := h.repo.ListLatest(r.Context(), spotID, r.URL.Query().Get("state"), page, pageSize)
	if err != nil {
		log.Printf("list signals: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list signals")
		return
	}
	writeJSON(w, http.StatusOK, model.OKPagedResponse(signals, total, page, pageSize))
}

// CountBySpot returns the anonymous pulse counts of a spot (Maybe / Going / Here) to anyone.
func (h *SignalHandler) CountBySpot(w http.ResponseWriter, r *http.Request) {
	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid spot ID")
		return
	}

	counts, err := h.repo.CountBySpot(r.Context(), spotID)
	if err != nil {
		log.Printf("count signals error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to count signals for spot")
		return
	}

	writeJSON(w, http.StatusOK, counts)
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

	writeNoContent(w)
}

// SetMessage lets a person change the message on their own pulse; the host reads it in the list of who is coming.
func (h *SignalHandler) SetMessage(w http.ResponseWriter, r *http.Request) {
	signalID, err := uuid.Parse(chi.URLParam(r, "signalId"))
	personID := callerPersonID(r)
	if err != nil || personID == nil {
		writeError(w, http.StatusBadRequest, "invalid signal ID")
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
	found, ok := h.Safety.checkWords(w, r, req.Text)
	if !ok {
		return
	}
	if err := h.repo.SetMessage(r.Context(), signalID, *personID, strings.TrimSpace(req.Text)); err != nil {
		writeError(w, http.StatusNotFound, "signal not found")
		return
	}
	h.Safety.noteText(r.Context(), found, "Message to the host: "+req.Text, nil, personID)
	writeNoContent(w)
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

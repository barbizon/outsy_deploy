package handler

import (
	"time"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type RatingHandler struct {
	repo      repository.RatingRepository
	spotRepo repository.SpotRepository
	// Safety, when set, checks the comments.
	Safety *Safety
}

func NewRatingHandler(repo repository.RatingRepository, spotRepo ...repository.SpotRepository) *RatingHandler {
	h := &RatingHandler{repo: repo}
	if len(spotRepo) > 0 {
		h.spotRepo = spotRepo[0]
	}
	return h
}

func (h *RatingHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateRatingRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Verify the caller is the person specified in the request
	if !requireCallerIsPerson(w, r, req.PersonID) {
		return
	}

	// Prevent self-interaction, and rating a spot that hasn't started yet
	if h.spotRepo != nil {
		spot, err := h.spotRepo.FindByID(r.Context(), req.SpotID)
		if err == nil && spot != nil && spot.OwnerID != nil && *spot.OwnerID == req.PersonID {
			writeError(w, http.StatusForbidden, "cannot interact with your own activity")
			return
		}
		if err == nil && spot != nil && spot.EventStart != nil && spot.EventStart.After(time.Now()) {
			writeError(w, http.StatusBadRequest, "this spot hasn't started yet")
			return
		}
	}

	found, ok := h.Safety.checkWords(w, r, req.Comment)
	if !ok {
		return
	}

	id, err := h.repo.Create(r.Context(), req)
	if err != nil {
		log.Printf("create rating error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to create rating")
		return
	}

	h.Safety.noteText(r.Context(), found, "Comment on a rating: "+req.Comment, nil, &req.PersonID)
	writeJSON(w, http.StatusCreated, model.IDResponse{ID: id})
}

func (h *RatingHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := model.NewRatingFilter(r)

	ratings, total, err := h.repo.List(r.Context(), filter)
	if err != nil {
		log.Printf("list ratings error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list ratings")
		return
	}

	writeJSON(w, http.StatusOK, model.OKPagedResponse(ratings, total, filter.GetPage(), filter.GetPageSize()))
}

func (h *RatingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ratingID, err := uuid.Parse(chi.URLParam(r, "ratingId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid rating ID")
		return
	}

	if err := h.repo.Delete(r.Context(), ratingID, callerPersonID(r)); err != nil {
		log.Printf("delete rating error: %v", err)
		writeError(w, http.StatusNotFound, "rating not found")
		return
	}

	writeNoContent(w)
}

func (h *RatingHandler) GetSpotSummary(w http.ResponseWriter, r *http.Request) {
	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid spot ID")
		return
	}

	summary, err := h.repo.GetSpotSummary(r.Context(), spotID)
	if err != nil {
		log.Printf("get spot rating summary error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to get rating summary")
		return
	}

	writeJSON(w, http.StatusOK, summary)
}

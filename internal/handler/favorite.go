package handler

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type FavoriteHandler struct {
	repo      repository.FavoriteRepository
	spotRepo repository.SpotRepository
}

func NewFavoriteHandler(repo repository.FavoriteRepository, spotRepo ...repository.SpotRepository) *FavoriteHandler {
	h := &FavoriteHandler{repo: repo}
	if len(spotRepo) > 0 {
		h.spotRepo = spotRepo[0]
	}
	return h
}

func (h *FavoriteHandler) Add(w http.ResponseWriter, r *http.Request) {
	var req model.AddFavoriteRequest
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

	// Prevent self-interaction
	if h.spotRepo != nil {
		spot, err := h.spotRepo.FindByID(r.Context(), req.SpotID)
		if err == nil && spot != nil && spot.OwnerID != nil && *spot.OwnerID == req.PersonID {
			writeError(w, http.StatusForbidden, "cannot interact with your own activity")
			return
		}
	}

	id, err := h.repo.Add(r.Context(), req)
	if err != nil {
		log.Printf("add favorite error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to add favorite")
		return
	}

	writeJSON(w, http.StatusCreated, model.IDResponse{ID: id})
}

func (h *FavoriteHandler) Remove(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid spot ID")
		return
	}

	if err := h.repo.Remove(r.Context(), personID, spotID); err != nil {
		log.Printf("remove favorite error: %v", err)
		writeError(w, http.StatusNotFound, "favorite not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *FavoriteHandler) List(w http.ResponseWriter, r *http.Request) {
	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}
	if !requireCallerIsPerson(w, r, personID) {
		return
	}

	filter := model.NewFavoriteFilter(r)
	filter.PersonID = &personID

	favorites, total, err := h.repo.List(r.Context(), filter)
	if err != nil {
		log.Printf("list favorites error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list favorites")
		return
	}

	writeJSON(w, http.StatusOK, model.PaginatedFavorites{
		Favorites: favorites,
		Total:     total,
		Page:      filter.GetPage(),
		PageSize:  filter.GetPageSize(),
	})
}

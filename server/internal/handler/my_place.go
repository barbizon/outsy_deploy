package handler

import (
	"context"
	"log"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
)

// MyPlaceStore keeps each person's own places (home, work, one more).
type MyPlaceStore interface {
	List(ctx context.Context, personID uuid.UUID) ([]model.MyPlace, error)
	Save(ctx context.Context, personID uuid.UUID, place model.MyPlace) error
	Delete(ctx context.Context, personID uuid.UUID, kind string) error
}

type MyPlaceHandler struct {
	store MyPlaceStore
}

func NewMyPlaceHandler(store MyPlaceStore) *MyPlaceHandler {
	return &MyPlaceHandler{store: store}
}

// List returns the caller's places.
func (h *MyPlaceHandler) List(w http.ResponseWriter, r *http.Request) {
	personID, ok := callerPerson(w, r)
	if !ok {
		return
	}
	places, err := h.store.List(r.Context(), personID)
	if err != nil {
		log.Printf("list places error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to read places")
		return
	}
	writeJSON(w, http.StatusOK, places)
}

// Save sets the caller's place of the kind in the URL.
func (h *MyPlaceHandler) Save(w http.ResponseWriter, r *http.Request) {
	personID, ok := callerPerson(w, r)
	if !ok {
		return
	}
	var place model.MyPlace
	if err := decodeJSON(r, &place); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	place.Kind = chi.URLParam(r, "kind")
	if !slices.Contains(model.MyPlaceKinds, place.Kind) {
		writeError(w, http.StatusBadRequest, "kind must be home, work or star")
		return
	}
	if err := model.ValidateCoordinates(place.Lat, place.Lng); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.store.Save(r.Context(), personID, place); err != nil {
		log.Printf("save place error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to save the place")
		return
	}
	writeNoContent(w)
}

func (h *MyPlaceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	personID, ok := callerPerson(w, r)
	if !ok {
		return
	}
	if err := h.store.Delete(r.Context(), personID, chi.URLParam(r, "kind")); err != nil {
		log.Printf("delete place error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to remove the place")
		return
	}
	writeNoContent(w)
}

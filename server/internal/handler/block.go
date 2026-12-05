package handler

import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
)

// BlockStore keeps who blocked whom.
type BlockStore interface {
	Block(ctx context.Context, blockerID, blockedID uuid.UUID) error
	Unblock(ctx context.Context, blockerID, blockedID uuid.UUID) error
	List(ctx context.Context, blockerID uuid.UUID) ([]model.BlockedPerson, error)
	Between(ctx context.Context, a, b uuid.UUID) (bool, error)
	PartedFrom(ctx context.Context, personID uuid.UUID) ([]uuid.UUID, error)
}

// BlockHandler: a person blocks another, sees who they blocked, and unblocks.
type BlockHandler struct {
	repo BlockStore
}

func NewBlockHandler(repo BlockStore) *BlockHandler {
	return &BlockHandler{repo: repo}
}

func (h *BlockHandler) List(w http.ResponseWriter, r *http.Request) {
	me := callerPersonID(r)
	if me == nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}
	people, err := h.repo.List(r.Context(), *me)
	if err != nil {
		log.Printf("list blocked people error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list blocked people")
		return
	}
	writeJSON(w, http.StatusOK, people)
}

func (h *BlockHandler) Block(w http.ResponseWriter, r *http.Request) {
	me := callerPersonID(r)
	if me == nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}
	var req model.BlockRequest
	if err := decodeJSON(r, &req); err != nil || req.PersonID == uuid.Nil || req.PersonID == *me {
		writeError(w, http.StatusBadRequest, "invalid person")
		return
	}
	if err := h.repo.Block(r.Context(), *me, req.PersonID); err != nil {
		log.Printf("block person error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to block")
		return
	}
	writeNoContent(w)
}

func (h *BlockHandler) Unblock(w http.ResponseWriter, r *http.Request) {
	me := callerPersonID(r)
	if me == nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}
	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}
	if err := h.repo.Unblock(r.Context(), *me, personID); err != nil {
		log.Printf("unblock person error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to unblock")
		return
	}
	writeNoContent(w)
}

// partedFromOwner is true when the caller and the spot's owner blocked one another.
// Admins and spots without an owner are never parted; blocks may be nil (no block store).
func partedFromOwner(r *http.Request, blocks BlockStore, spot *model.Spot) bool {
	me := callerPersonID(r)
	if blocks == nil || me == nil || spot.OwnerID == nil {
		return false
	}
	parted, err := blocks.Between(r.Context(), *me, *spot.OwnerID)
	if err != nil {
		log.Printf("check block error: %v", err)
	}
	return parted
}

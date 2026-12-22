package handler

import (
	"log"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type CircleHandler struct {
	repo repository.CircleRepository
	// Safety, when set, checks the names.
	Safety *Safety
}

func NewCircleHandler(repo repository.CircleRepository) *CircleHandler {
	return &CircleHandler{repo: repo}
}

func (h *CircleHandler) Create(w http.ResponseWriter, r *http.Request) {
	ownerID := callerPersonID(r)
	if ownerID == nil {
		writeError(w, http.StatusForbidden, "must be a person to create a circle")
		return
	}

	var req model.CreateCircleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	found, ok := h.Safety.checkWords(w, r, req.Name, req.Description)
	if !ok {
		return
	}

	id, err := h.repo.Create(r.Context(), *ownerID, req)
	if err != nil {
		log.Printf("create circle error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to create circle")
		return
	}

	h.Safety.noteText(r.Context(), found, "Circle: "+req.Name+"\n"+req.Description, nil, ownerID)
	writeJSON(w, http.StatusCreated, model.IDResponse{ID: id})
}

func (h *CircleHandler) Update(w http.ResponseWriter, r *http.Request) {
	ownerID := callerPersonID(r)
	if ownerID == nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	circleID, err := uuid.Parse(chi.URLParam(r, "circleId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid circle ID")
		return
	}

	var req model.UpdateCircleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	found, ok := h.Safety.checkWords(w, r, req.Name, req.Description)
	if !ok {
		return
	}

	if err := h.repo.Update(r.Context(), circleID, *ownerID, req); err != nil {
		log.Printf("update circle error: %v", err)
		writeError(w, http.StatusNotFound, "circle not found or unauthorized")
		return
	}
	h.Safety.noteText(r.Context(), found, "Circle: "+req.Name+"\n"+req.Description, nil, ownerID)

	writeNoContent(w)
}

func (h *CircleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ownerID := callerPersonID(r)
	if ownerID == nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	circleID, err := uuid.Parse(chi.URLParam(r, "circleId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid circle ID")
		return
	}

	if err := h.repo.Delete(r.Context(), circleID, *ownerID); err != nil {
		log.Printf("delete circle error: %v", err)
		writeError(w, http.StatusNotFound, "circle not found or unauthorized")
		return
	}

	writeNoContent(w)
}

func (h *CircleHandler) ListByOwner(w http.ResponseWriter, r *http.Request) {
	ownerID := callerPersonID(r)
	if ownerID == nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	circles, err := h.repo.ListByOwner(r.Context(), *ownerID)
	if err != nil {
		log.Printf("list circles error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list circles")
		return
	}

	writeJSON(w, http.StatusOK, circles)
}

func (h *CircleHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	circleID, err := uuid.Parse(chi.URLParam(r, "circleId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid circle ID")
		return
	}

	members, err := h.repo.ListMembers(r.Context(), circleID)
	if err != nil {
		log.Printf("list circle members error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list circle members")
		return
	}
	// Only the circle's owner, its members and admins see who is in it.
	if me := callerPersonID(r); !IsAdmin(r) && (me == nil || !slices.ContainsFunc(members, func(m model.CircleMemberListItem) bool { return m.PersonID == *me })) {
		circle, err := h.repo.FindByID(r.Context(), circleID)
		if err != nil || me == nil || circle.OwnerID != *me {
			writeError(w, http.StatusNotFound, "circle not found")
			return
		}
	}

	writeJSON(w, http.StatusOK, members)
}

func (h *CircleHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	ownerID := callerPersonID(r)
	if ownerID == nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	circleID, err := uuid.Parse(chi.URLParam(r, "circleId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid circle ID")
		return
	}

	var req model.AddCircleMemberRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.repo.AddMember(r.Context(), circleID, req.PersonID, *ownerID); err != nil {
		log.Printf("add circle member error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to add member")
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// Join adds the caller to the circle whose code they typed.
func (h *CircleHandler) Join(w http.ResponseWriter, r *http.Request) {
	personID := callerPersonID(r)
	if personID == nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	var req model.JoinCircleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	joined, err := h.repo.JoinByCode(r.Context(), req.Code, *personID)
	if err != nil {
		log.Printf("join circle error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to join the circle")
		return
	}
	if joined == nil {
		writeError(w, http.StatusNotFound, "no circle with this code")
		return
	}

	writeJSON(w, http.StatusOK, joined)
}

func (h *CircleHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	ownerID := callerPersonID(r)
	if ownerID == nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	circleID, err := uuid.Parse(chi.URLParam(r, "circleId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid circle ID")
		return
	}

	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}

	if err := h.repo.RemoveMember(r.Context(), circleID, personID, *ownerID); err != nil {
		log.Printf("remove circle member error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to remove member")
		return
	}

	writeNoContent(w)
}

func (h *CircleHandler) GetCirclesForSpot(w http.ResponseWriter, r *http.Request) {
	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid spot ID")
		return
	}

	ids, err := h.repo.GetCirclesForSpot(r.Context(), spotID)
	if err != nil {
		log.Printf("get circles for spot error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to get circles for spot")
		return
	}

	writeJSON(w, http.StatusOK, ids)
}

func (h *CircleHandler) ListWithMember(w http.ResponseWriter, r *http.Request) {
	ownerID := callerPersonID(r)
	if ownerID == nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}

	ids, err := h.repo.ListCirclesWithMember(r.Context(), *ownerID, personID)
	if err != nil {
		log.Printf("list circles with member error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list circles for person")
		return
	}

	writeJSON(w, http.StatusOK, ids)
}

package handler

import (
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type FeedbackHandler struct {
	repo repository.FeedbackRepository
}

func NewFeedbackHandler(repo repository.FeedbackRepository) *FeedbackHandler {
	return &FeedbackHandler{repo: repo}
}

func (h *FeedbackHandler) Create(w http.ResponseWriter, r *http.Request) {
	entity := AppEntityFromContext(r.Context())
	if entity == nil || entity.Type != "person" {
		writeError(w, http.StatusForbidden, "must be a person to submit feedback")
		return
	}
	userID := entity.ID

	var req model.CreateFeedbackRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.repo.Create(r.Context(), userID, req)
	if err != nil {
		log.Printf("create feedback error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to submit feedback")
		return
	}

	writeJSON(w, http.StatusCreated, model.IDResponse{ID: id})
}

func (h *FeedbackHandler) List(w http.ResponseWriter, r *http.Request) {
	if UserFromContext(r.Context()) == nil {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	page := 1
	pageSize := 20
	if v := r.URL.Query().Get("page"); v != "" {
		if p, _ := strconv.Atoi(v); p > 0 {
			page = p
		}
	}
	if v := r.URL.Query().Get("page_size"); v != "" {
		if ps, _ := strconv.Atoi(v); ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	data, err := h.repo.List(r.Context(), page, pageSize)
	if err != nil {
		log.Printf("list feedback error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list feedback")
		return
	}
	writeJSON(w, http.StatusOK, model.OKPagedResponse(data.Feedbacks, data.Total, data.Page, data.PageSize))
}

func (h *FeedbackHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if UserFromContext(r.Context()) == nil {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid feedback ID")
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		log.Printf("delete feedback error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to delete feedback")
		return
	}
	writeNoContent(w)
}

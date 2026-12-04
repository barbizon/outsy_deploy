package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/filestore"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type SignalHistoryHandler struct {
	repo  repository.SignalHistoryRepository
	files *filestore.Store
}

func NewSignalHistoryHandler(repo repository.SignalHistoryRepository, files *filestore.Store) *SignalHistoryHandler {
	return &SignalHistoryHandler{repo: repo, files: files}
}

func (h *SignalHistoryHandler) ListForPerson(w http.ResponseWriter, r *http.Request) {
	personID, err := uuid.Parse(chi.URLParam(r, "personId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person ID")
		return
	}
	if !requireCallerIsPerson(w, r, personID) {
		return
	}

	filter := model.NewSignalHistoryFilter(r)
	filter.PersonID = &personID

	items, total, err := h.repo.List(r.Context(), filter)
	if err != nil {
		log.Printf("list signal history for person error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list signal history")
		return
	}

	if items == nil {
		items = []model.SignalHistoryItem{}
	}

	writeJSON(w, http.StatusOK, model.OKPagedResponse(items, total, filter.GetPage(), filter.GetPageSize()))
}

func (h *SignalHistoryHandler) MoveToHistory(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	count, err := h.repo.MoveToHistory(r.Context())
	if err != nil {
		log.Printf("move to history error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to move signals to history")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"moved": count})
}

func (h *SignalHistoryHandler) CleanHistory(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	days := 30
	if v := r.URL.Query().Get("older_than_days"); v != "" {
		if d, err := strconv.Atoi(v); err == nil && d > 0 {
			days = d
		}
	}

	// Export records before deleting
	var exportURL string
	items, err := h.repo.ListOlderThan(r.Context(), days)
	if err != nil {
		log.Printf("list older than error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list history for export")
		return
	}

	if len(items) > 0 {
		data, err := json.MarshalIndent(items, "", "  ")
		if err != nil {
			log.Printf("marshal export error: %v", err)
			writeError(w, http.StatusInternalServerError, "failed to export history")
			return
		}

		filename := fmt.Sprintf("exports/history-%s.json", time.Now().Format("2006-01-02"))
		url, err := h.files.SaveFile(filename, bytes.NewReader(data))
		if err != nil {
			log.Printf("save export error: %v", err)
			writeError(w, http.StatusInternalServerError, "failed to save export file")
			return
		}
		exportURL = url
	}

	count, err := h.repo.CleanHistory(r.Context(), days)
	if err != nil {
		log.Printf("clean history error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to clean history")
		return
	}

	resp := map[string]any{
		"deleted":        count,
		"older_than_days": days,
	}
	if exportURL != "" {
		resp["export_url"] = exportURL
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *SignalHistoryHandler) List(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	filter := model.NewSignalHistoryFilter(r)

	items, total, err := h.repo.List(r.Context(), filter)
	if err != nil {
		log.Printf("list signal history error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list signal history")
		return
	}

	if items == nil {
		items = []model.SignalHistoryItem{}
	}

	writeJSON(w, http.StatusOK, model.OKPagedResponse(items, total, filter.GetPage(), filter.GetPageSize()))
}

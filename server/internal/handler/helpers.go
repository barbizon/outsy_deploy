package handler

import (
	"encoding/json"
	"net/http"

	"github.com/outsy/server/internal/model"
)

// writeJSON wraps v in APIResponse and writes JSON.
// If v is already an APIResponse, it is written as-is.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	var resp interface{}
	switch val := v.(type) {
	case model.APIResponse:
		resp = val
	default:
		resp = model.OKResponse(v)
	}
	json.NewEncoder(w).Encode(resp)
}

// writeError writes a unified error response.
func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(model.ErrResponse(msg))
}

// writeNoContent writes a 200 OK with null data (replaces 204 No Content).
// Using 200 instead of 204 so the body is readable by all clients.
func writeNoContent(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, model.OKResponse(nil))
}

const maxBodySize = 1 << 20 // 1 MB

func decodeJSON(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, maxBodySize)
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

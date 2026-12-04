package handler

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/outsy/server/internal/mapbuild"
	"github.com/outsy/server/internal/repository"
)

// CampaignStore lists the running campaigns meant for a country and city.
type CampaignStore interface {
	ListActive(ctx context.Context, country, city string) ([]repository.Campaign, error)
}

type CampaignHandler struct {
	store CampaignStore
}

func NewCampaignHandler(store CampaignStore) *CampaignHandler {
	return &CampaignHandler{store: store}
}

// List returns the running campaigns for where the caller is: ?country=IL&lat=..&lng=..
// The city is the country's city of 100,000+ nearest to the point.
func (h *CampaignHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	country := strings.ToUpper(q.Get("country"))
	lat, _ := strconv.ParseFloat(q.Get("lat"), 64)
	lng, _ := strconv.ParseFloat(q.Get("lng"), 64)
	city := ""
	if c, ok := mapbuild.NearestCity(country, lat, lng); ok {
		city = c.Name
	}
	campaigns, err := h.store.ListActive(r.Context(), country, city)
	if err != nil {
		log.Printf("list campaigns error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list campaigns")
		return
	}
	writeJSON(w, http.StatusOK, campaigns)
}

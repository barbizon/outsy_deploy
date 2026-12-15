package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/outsy/server/internal/model"
)

// geocodeURL is OpenStreetMap's public reverse lookup. Its terms allow one request a second.
const geocodeURL = "https://nominatim.openstreetmap.org/reverse"

// GeocodeHandler names the place at a point, from OpenStreetMap, so the apps do not each ask a third party
// and what is asked is only a rounded point, never who asks. Answers are kept, so a place is looked up once.
type GeocodeHandler struct {
	url    string
	client *http.Client

	mu     sync.Mutex
	last   time.Time
	cached map[string]string
}

func NewGeocodeHandler() *GeocodeHandler {
	return &GeocodeHandler{url: geocodeURL, client: &http.Client{Timeout: 4 * time.Second}, cached: map[string]string{}}
}

// Reverse answers {"name": "Bareket 9, Petah Tikva"}; the name is empty when the lookup has nothing,
// and the app then uses the phone's own lookup.
func (h *GeocodeHandler) Reverse(w http.ResponseWriter, r *http.Request) {
	lat, errLat := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, errLng := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if errLat != nil || errLng != nil {
		writeError(w, http.StatusBadRequest, "lat and lng are required")
		return
	}
	if err := model.ValidateCoordinates(lat, lng); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	lang := strings.TrimSpace(r.URL.Query().Get("lang"))
	if len(lang) > 5 {
		lang = ""
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": h.name(r.Context(), lat, lng, lang)})
}

// name rounds the point to about 11 m, which is also what the answers are kept by.
func (h *GeocodeHandler) name(ctx context.Context, lat, lng float64, lang string) string {
	key := fmt.Sprintf("%.4f,%.4f,%s", lat, lng, lang)
	h.mu.Lock()
	defer h.mu.Unlock()
	if name, ok := h.cached[key]; ok {
		return name
	}
	// One request a second, as the lookup asks
	if wait := time.Second - time.Since(h.last); wait > 0 {
		time.Sleep(wait)
	}
	h.last = time.Now()
	name := h.lookup(ctx, lat, lng, lang)
	h.remember(key, name)
	return name
}

func (h *GeocodeHandler) remember(key, name string) {
	if name == "" {
		return
	}
	if len(h.cached) > 5000 {
		h.cached = map[string]string{}
	}
	h.cached[key] = name
}

// CityName names the city around a point for the promo page, which must never queue behind other lookups:
// while one is running, or the one-a-second pause is not over, a place not seen before gets "".
func (h *GeocodeHandler) CityName(ctx context.Context, lat, lng float64, lang string) string {
	if !h.mu.TryLock() {
		return ""
	}
	defer h.mu.Unlock()
	key := fmt.Sprintf("%.4f,%.4f,%s", lat, lng, lang)
	name, ok := h.cached[key]
	if !ok {
		if time.Since(h.last) < time.Second {
			return ""
		}
		h.last = time.Now()
		name = h.lookup(ctx, lat, lng, lang)
		h.remember(key, name)
	}
	if i := strings.LastIndex(name, ", "); i >= 0 {
		return name[i+2:]
	}
	return name
}

func (h *GeocodeHandler) lookup(ctx context.Context, lat, lng float64, lang string) string {
	q := url.Values{"format": {"jsonv2"}, "zoom": {"18"}, "addressdetails": {"1"},
		"lat": {fmt.Sprintf("%.4f", lat)}, "lon": {fmt.Sprintf("%.4f", lng)}}
	if lang != "" {
		q.Set("accept-language", lang)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.url+"?"+q.Encode(), nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "outsy-server")
	resp, err := h.client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var body struct {
		Address struct {
			Road        string `json:"road"`
			HouseNumber string `json:"house_number"`
			City        string `json:"city"`
			Town        string `json:"town"`
			Village     string `json:"village"`
			Suburb      string `json:"suburb"`
		} `json:"address"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return ""
	}
	a := body.Address
	street := strings.TrimSpace(a.Road + " " + a.HouseNumber)
	place := firstNonEmpty(a.City, a.Town, a.Village, a.Suburb)
	return strings.Join(nonEmpty(street, place), ", ")
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func nonEmpty(values ...string) []string {
	var out []string
	for _, v := range values {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

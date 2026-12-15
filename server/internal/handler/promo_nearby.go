package handler

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/outsy/server/internal/repository"
)

const (
	promoRadiusKm  = 3 // how far the page looks unless it asks for another of promoRadii
	promoMaxSpots  = 8
	promoMaxTitle  = 48
	promoMaxBody   = 256
	promoCoordStep = 100.0   // spots are looked for around the point rounded to 0.01 degree (about 1 km)
	promoPlaceStep = 10000.0 // the address is looked up at the point rounded to 0.0001 degree (about 11 m)
)

// PromoSpotSource finds the spots the promo page may show.
type PromoSpotSource interface {
	Nearest(ctx context.Context, lat, lng, radiusKm float64, limit int) ([]repository.PromoSpot, error)
}

// PromoNearbyHandler answers the promo page's "what is around me" button. It is separate from the app's
// API on purpose: no login, so it shows little (what and roughly where, never who) and only to our own page.
type PromoNearbyHandler struct {
	spots  PromoSpotSource
	places PromoPlaceNamer
}

// PromoPlaceNamer names the street and city at a point ("" when it has no answer right now).
type PromoPlaceNamer interface {
	PlaceName(ctx context.Context, lat, lng float64, lang string) string
}

func NewPromoNearbyHandler(spots PromoSpotSource, places PromoPlaceNamer) *PromoNearbyHandler {
	return &PromoNearbyHandler{spots: spots, places: places}
}

// promoRadii are the distances the page offers, in km.
var promoRadii = map[int]bool{1: true, 3: true, 5: true, 10: true, 25: true}

// promoLangs are the languages the page has; anything else is asked for in English.
var promoLangs = map[string]bool{"en": true, "he": true, "it": true, "ru": true}

type promoNearbyRequest struct {
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
	Lang string  `json:"lang"`
	// RadiusKm is one of promoRadii; 0 or anything else looks promoRadiusKm around.
	RadiusKm int `json:"radius_km"`
}

type promoNearbySpot struct {
	Title    string  `json:"title"`
	Category string  `json:"category"`
	Static   bool    `json:"static"`
	EastKm   float64 `json:"east_km"`
	NorthKm  float64 `json:"north_km"`
}

// fromOurPage lets through only requests our own promo page makes: a browser tells us (Sec-Fetch-Site,
// Origin) when another site is calling.
func fromOurPage(r *http.Request) bool {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(u.Host, r.Host) {
			return false
		}
	}
	return true
}

func round(v, to float64) float64 { return math.Round(v*to) / to }

func (h *PromoNearbyHandler) Nearby(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !fromOurPage(r) {
		writeError(w, http.StatusForbidden, "not allowed")
		return
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "send JSON")
		return
	}
	var req promoNearbyRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, promoMaxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || math.IsNaN(req.Lat) || math.IsNaN(req.Lng) || math.Abs(req.Lat) > 90 || math.Abs(req.Lng) > 180 {
		writeError(w, http.StatusBadRequest, "invalid location")
		return
	}
	lat, lng := round(req.Lat, promoCoordStep), round(req.Lng, promoCoordStep)
	if !promoLangs[req.Lang] {
		req.Lang = "en"
	}

	if !promoRadii[req.RadiusKm] {
		req.RadiusKm = promoRadiusKm
	}

	found, err := h.spots.Nearest(r.Context(), lat, lng, float64(req.RadiusKm), promoMaxSpots)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to look around")
		return
	}
	out := make([]promoNearbySpot, 0, len(found))
	for _, s := range found {
		out = append(out, promoNearbySpot{
			Title:    clip(s.Title, promoMaxTitle),
			Category: s.Category,
			Static:   s.Static,
			EastKm:   round(s.EastKm, 10),
			NorthKm:  round(s.NorthKm, 10),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"radius_km": req.RadiusKm,
		"place":     h.places.PlaceName(r.Context(), round(req.Lat, promoPlaceStep), round(req.Lng, promoPlaceStep), req.Lang),
		"spots":     out,
	})
}

// clip cuts text to n characters (not bytes).
func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

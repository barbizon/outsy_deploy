package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/outsy/server/internal/repository"
)

type fakePlaces struct {
	lat, lng float64
	lang     string
}

func (f *fakePlaces) PlaceName(_ context.Context, lat, lng float64, lang string) string {
	f.lat, f.lng, f.lang = lat, lng, lang
	return "Bareket 9, Petah Tikva"
}

type fakePromoSpots struct{ lat, lng, radius float64 }

func (f *fakePromoSpots) Nearest(_ context.Context, lat, lng, radius float64, _ int) ([]repository.PromoSpot, error) {
	f.lat, f.lng, f.radius = lat, lng, radius
	return []repository.PromoSpot{{Title: strings.Repeat("é", 80), Category: "food", EastKm: 1.234, NorthKm: -0.56}}, nil
}

func promoCall(h *PromoNearbyHandler, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "http://outsy.test/promo/nearby", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.Nearby(w, req)
	return w
}

func TestPromoNearby(t *testing.T) {
	src := &fakePromoSpots{}
	places := &fakePlaces{}
	h := NewPromoNearbyHandler(src, places)

	w := promoCall(h, `{"lat":32.08531,"lng":34.78176}`, map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "http://outsy.test"})
	if w.Code != http.StatusOK {
		t.Fatalf("own page: %d %s", w.Code, w.Body)
	}
	if src.lat != 32.09 || src.lng != 34.78 {
		t.Fatalf("the point must be rounded to about 1 km, got %v,%v", src.lat, src.lng)
	}
	body := w.Body.String()
	if !strings.Contains(body, `"east_km":1.2`) || !strings.Contains(body, `"north_km":-0.6`) {
		t.Fatalf("offsets must be rounded to 100 m: %s", body)
	}
	if strings.Contains(body, strings.Repeat("é", 80)) || !strings.Contains(body, "…") {
		t.Fatalf("title must be cut: %s", body)
	}
	if !strings.Contains(body, `"place":"Bareket 9, Petah Tikva"`) || places.lang != "en" {
		t.Fatalf("the address must be named, in English unless the page asks otherwise: %s", body)
	}
	if places.lat != 32.0853 || places.lng != 34.7818 {
		t.Fatalf("the address is looked up at about 11 m, not 1 km, got %v,%v", places.lat, places.lng)
	}
	promoCall(h, `{"lat":32,"lng":34,"lang":"he"}`, nil)
	if places.lang != "he" {
		t.Fatalf("the page's language must reach the lookup, got %q", places.lang)
	}
	promoCall(h, `{"lat":32,"lng":34,"lang":"../x"}`, nil)
	if places.lang != "en" {
		t.Fatalf("an unknown language must fall back to English, got %q", places.lang)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("answers must not be cached")
	}
}

func TestPromoNearbyRefusesOtherSitesAndBadInput(t *testing.T) {
	h := NewPromoNearbyHandler(&fakePromoSpots{}, &fakePlaces{})
	ok := `{"lat":32,"lng":34}`
	for name, c := range map[string]struct {
		body    string
		headers map[string]string
		want    int
	}{
		"other site":      {ok, map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		"other origin":    {ok, map[string]string{"Origin": "https://evil.example"}, http.StatusForbidden},
		"no browser info": {ok, nil, http.StatusOK},
		"bad latitude":    {`{"lat":91,"lng":34}`, nil, http.StatusBadRequest},
		"unknown field":   {`{"lat":32,"lng":34,"radius":900}`, nil, http.StatusBadRequest},
		"not json":        {`lat=32`, nil, http.StatusBadRequest},
		"too big":         {`{"lat":32,"lng":34,"x":"` + strings.Repeat("a", 400) + `"}`, nil, http.StatusBadRequest},
	} {
		if got := promoCall(h, c.body, c.headers).Code; got != c.want {
			t.Errorf("%s: got %d, want %d", name, got, c.want)
		}
	}
}

func TestPromoNearbyRadius(t *testing.T) {
	src := &fakePromoSpots{}
	h := NewPromoNearbyHandler(src, &fakePlaces{})
	for body, want := range map[string]float64{
		`{"lat":32,"lng":34}`:                  3,
		`{"lat":32,"lng":34,"radius_km":10}`:   10,
		`{"lat":32,"lng":34,"radius_km":5000}`: 3,
		`{"lat":32,"lng":34,"radius_km":-1}`:   3,
	} {
		promoCall(h, body, nil)
		if src.radius != want {
			t.Errorf("%s: looked %v km around, want %v", body, src.radius, want)
		}
	}
}

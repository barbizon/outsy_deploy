package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func newGeocodeTest(t *testing.T, reply string) (*GeocodeHandler, *int32) {
	t.Helper()
	var calls int32
	osm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Write([]byte(reply))
	}))
	t.Cleanup(osm.Close)
	h := NewGeocodeHandler()
	h.url = osm.URL
	h.last = time.Now().Add(-time.Minute)
	return h, &calls
}

func geocodeName(t *testing.T, h *GeocodeHandler, query string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.Reverse(rec, httptest.NewRequest(http.MethodGet, "/geocode/reverse?"+query, nil))
	var env struct {
		Data struct {
			Name string `json:"name"`
		} `json:"data"`
	}
	json.NewDecoder(rec.Body).Decode(&env)
	return rec.Code, env.Data.Name
}

func TestGeocodeNamesStreetAndCity(t *testing.T) {
	h, _ := newGeocodeTest(t, `{"address":{"road":"Bareket","house_number":"9","town":"Petah Tikva","suburb":"Ramat Siv"}}`)
	code, name := geocodeName(t, h, "lat=32.0896&lng=34.8586")
	if code != http.StatusOK || name != "Bareket 9, Petah Tikva" {
		t.Fatalf("got %d %q", code, name)
	}
}

func TestGeocodeAsksOnceForTheSamePlace(t *testing.T) {
	h, calls := newGeocodeTest(t, `{"address":{"road":"Bareket","city":"Petah Tikva"}}`)
	geocodeName(t, h, "lat=32.08961&lng=34.85861")
	geocodeName(t, h, "lat=32.08962&lng=34.85862")
	if *calls != 1 {
		t.Fatalf("lookups = %d, want 1", *calls)
	}
}

func TestGeocodeRejectsABadPoint(t *testing.T) {
	h, _ := newGeocodeTest(t, `{}`)
	if code, _ := geocodeName(t, h, "lat=abc&lng=34"); code != http.StatusBadRequest {
		t.Fatalf("code = %d", code)
	}
	if code, _ := geocodeName(t, h, "lat=95&lng=34"); code != http.StatusBadRequest {
		t.Fatalf("code = %d", code)
	}
}

func TestGeocodeEmptyNameWhenTheLookupFails(t *testing.T) {
	h, _ := newGeocodeTest(t, `not json`)
	if code, name := geocodeName(t, h, "lat=32&lng=34"); code != http.StatusOK || name != "" {
		t.Fatalf("got %d %q", code, name)
	}
}

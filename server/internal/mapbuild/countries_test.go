package mapbuild

import (
	"testing"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/planar"
)

func covers(t *testing.T, code string, lat, lng float64) bool {
	t.Helper()
	c, ok := Find(code)
	if !ok {
		t.Fatalf("no country %s", code)
	}
	return planar.MultiPolygonContains(c.Region().Area, orb.Point{lng, lat})
}

func TestIsraelMapCoversWhereThePeopleAre(t *testing.T) {
	places := map[string][2]float64{
		"Tel Aviv": {32.0853, 34.7818}, "Modiin": {31.8969, 35.0104}, "Jerusalem": {31.78, 35.22},
		"Ariel": {32.1, 35.17}, "Haifa Hadar": {32.81, 34.995}, "Haifa port": {32.82, 34.998},
		"Eilat": {29.55, 34.95}, "Gaza": {31.5, 34.46},
	}
	for name, p := range places {
		if !covers(t, "IL", p[0], p[1]) {
			t.Errorf("the Israel map does not cover %s", name)
		}
	}
}

func TestIsraelMapStopsAtItsNeighbours(t *testing.T) {
	for name, p := range map[string][2]float64{"Amman": {31.95, 35.93}, "Cairo": {30.04, 31.24}, "open sea": {32.0, 34.2}} {
		if covers(t, "IL", p[0], p[1]) {
			t.Errorf("the Israel map covers %s", name)
		}
	}
}

func TestOtherCountriesAreUnchanged(t *testing.T) {
	il, _ := Find("IL")
	ps, _ := Find("PS")
	if len(ps.Region().Area) != len(ps.Area) || len(il.Region().Area) != len(il.Area)+len(ps.Area) {
		t.Fatal("only Israel gains a territory")
	}
}

// The app tests a point against the outline it is sent with an even-odd ray cast over every ring.
func TestAppOutlineOfIsraelCoversModiinAndJerusalem(t *testing.T) {
	il, _ := Find("IL")
	area := AppArea(il.Region())
	inside := func(lat, lng float64) bool {
		in := false
		for _, poly := range area {
			for _, ring := range poly {
				for i, j := 0, len(ring)-1; i < len(ring); j, i = i, i+1 {
					xi, yi, xj, yj := ring[i][0], ring[i][1], ring[j][0], ring[j][1]
					if (yi > lat) != (yj > lat) && lng < (xj-xi)*(lat-yi)/(yj-yi)+xi {
						in = !in
					}
				}
			}
		}
		return in
	}
	for name, p := range map[string][2]float64{"Modiin": {31.8969, 35.0104}, "Jerusalem": {31.78, 35.22}, "Haifa Hadar": {32.81, 34.995}, "Tel Aviv": {32.0853, 34.7818}} {
		if !inside(p[0], p[1]) {
			t.Errorf("the app would call %s outside the Israel map", name)
		}
	}
}

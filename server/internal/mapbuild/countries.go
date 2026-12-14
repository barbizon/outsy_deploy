// Package mapbuild cuts a country out of the free Protomaps world map into one of our hosted map files.
package mapbuild

import (
	_ "embed"
	"log"
	"sort"
	"strings"
	"sync"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
	"github.com/paulmach/orb/simplify"
)

// Country outlines from Natural Earth 1:50m (public domain), trimmed to ISO code + English name,
// coordinates rounded to 0.001° (≈ 100 m).
//
//go:embed countries.geojson
var countriesJSON []byte

// Country is one country we can build a map for.
type Country struct {
	Code string
	Name string
	Area orb.MultiPolygon
}

// CountryInfo is a country as listed in the admin console.
type CountryInfo struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

var (
	loadOnce  sync.Once
	byCode    map[string]Country
	countries []CountryInfo
)

func load() {
	byCode = map[string]Country{}
	fc, err := geojson.UnmarshalFeatureCollection(countriesJSON)
	if err != nil {
		log.Printf("mapbuild: read embedded countries.geojson: %v", err)
		return
	}
	for i := range fc.Features {
		f := fc.Features[i]
		code := f.Properties.MustString("code", "")
		var area orb.MultiPolygon
		switch g := f.Geometry.(type) {
		case orb.Polygon:
			area = orb.MultiPolygon{g}
		case orb.MultiPolygon:
			area = g
		}
		byCode[code] = Country{Code: code, Name: f.Properties.MustString("name", code), Area: area}
		countries = append(countries, CountryInfo{Code: code, Name: byCode[code].Name})
	}
	sort.Slice(countries, func(a, b int) bool { return countries[a].Name < countries[b].Name })
}

// Countries lists every country we can build, by name.
func Countries() []CountryInfo {
	loadOnce.Do(load)
	return countries
}

// Find returns the country with this ISO code ("GB").
func Find(code string) (Country, bool) {
	loadOnce.Do(load)
	c, ok := byCode[code]
	return c, ok
}

// Region is what one map file covers: a whole country or the area around a city.
type Region struct {
	// Key starts the file name: "il" for Israel, "gb-london" for London.
	Key  string
	Area orb.MultiPolygon
}

// alsoCovered are the territories a country's map includes. Natural Earth draws Israel without the West Bank and
// Gaza, and its coarse border leaves Modiin, Jerusalem and Ariel outside, so people there were shown the online map.
var alsoCovered = map[string][]string{"IL": {"PS"}}

// Region is the whole country, with the territories its map also covers.
func (c Country) Region() Region {
	area := c.Area
	for _, code := range alsoCovered[c.Code] {
		if other, ok := byCode[code]; ok {
			area = append(area[:len(area):len(area)], other.Area...)
		}
	}
	return Region{Key: strings.ToLower(c.Code), Area: area}
}

// AppArea is the region outline simplified to ≈ 2 km, small enough to send to the app, which uses it
// to decide whether the view is inside this map.
func AppArea(r Region) orb.MultiPolygon {
	return simplify.DouglasPeucker(0.02).MultiPolygon(r.Area.Clone())
}

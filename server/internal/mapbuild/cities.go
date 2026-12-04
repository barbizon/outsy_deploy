package mapbuild

import (
	_ "embed"
	"encoding/json"
	"log"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/paulmach/orb"
)

// Cities of 100,000+ people from Natural Earth populated places (public domain), as
// [code, name, lat, lng, population], biggest first within each country.
//
//go:embed cities.json
var citiesJSON []byte

// City is one city we can build a map around.
type City struct {
	Name       string  `json:"name"`
	Lat        float64 `json:"lat"`
	Lng        float64 `json:"lng"`
	Population int     `json:"population"`
}

var (
	citiesOnce sync.Once
	byCountry  map[string][]City
)

func loadCities() {
	byCountry = map[string][]City{}
	var rows [][]any
	if err := json.Unmarshal(citiesJSON, &rows); err != nil {
		log.Printf("mapbuild: read embedded cities.json: %v", err)
		return
	}
	for i := range rows {
		code, _ := rows[i][0].(string)
		name, _ := rows[i][1].(string)
		lat, _ := rows[i][2].(float64)
		lng, _ := rows[i][3].(float64)
		pop, _ := rows[i][4].(float64)
		byCountry[code] = append(byCountry[code], City{Name: name, Lat: lat, Lng: lng, Population: int(pop)})
	}
}

// Cities lists a country's cities, biggest first.
func Cities(country string) []City {
	citiesOnce.Do(loadCities)
	if list := byCountry[country]; list != nil {
		return list
	}
	return []City{}
}

// FindCity returns the country's city with this name.
func FindCity(country, name string) (City, bool) {
	list := Cities(country)
	for i := range list {
		if list[i].Name == name {
			return list[i], true
		}
	}
	return City{}, false
}

// NearestCity returns the country's city closest to the point.
func NearestCity(country string, lat, lng float64) (City, bool) {
	list := Cities(country)
	best, bestDist := -1, math.MaxFloat64
	cosLat := math.Cos(lat * math.Pi / 180)
	for i := range list {
		dLat, dLng := list[i].Lat-lat, (list[i].Lng-lng)*cosLat
		if d := dLat*dLat + dLng*dLng; d < bestDist {
			best, bestDist = i, d
		}
	}
	if best < 0 {
		return City{}, false
	}
	return list[best], true
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// CityRegion is a square of sizeKm × sizeKm around the city centre.
func CityRegion(country string, c City, sizeKm int) Region {
	half := float64(sizeKm) / 2
	dLat := half / 111.32
	dLng := half / (111.32 * math.Cos(c.Lat*math.Pi/180))
	ring := orb.Ring{
		{c.Lng - dLng, c.Lat - dLat}, {c.Lng + dLng, c.Lat - dLat},
		{c.Lng + dLng, c.Lat + dLat}, {c.Lng - dLng, c.Lat + dLat}, {c.Lng - dLng, c.Lat - dLat},
	}
	slug := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(c.Name), "-"), "-")
	return Region{
		Key:  strings.ToLower(country) + "-" + slug + "-" + strconv.Itoa(sizeKm) + "km",
		Area: orb.MultiPolygon{orb.Polygon{ring}},
	}
}

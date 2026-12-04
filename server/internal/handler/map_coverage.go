package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/mapbuild"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

// MapBuilder cuts a country or a city out of the Protomaps world build into a file we serve (mapbuild.Builder).
type MapBuilder interface {
	LatestSource(ctx context.Context) (mapbuild.Source, error)
	Estimate(ctx context.Context, r mapbuild.Region, src mapbuild.Source) (mapbuild.Estimate, error)
	Build(ctx context.Context, r mapbuild.Region, src mapbuild.Source, fileName string) (int64, error)
	Remove(fileName string) error
}

type MapCoverageHandler struct {
	repo    repository.MapCoverageRepository
	builder MapBuilder
	// mapsURL is where built files are served ("https://api.example.com/maps").
	mapsURL string

	// One batch of builds at a time, built one after another: each reads up to gigabytes from
	// Protomaps and writes them to disk.
	mu       sync.Mutex
	building bool
}

func NewMapCoverageHandler(repo repository.MapCoverageRepository, builder MapBuilder, mapsURL string) *MapCoverageHandler {
	return &MapCoverageHandler{repo: repo, builder: builder, mapsURL: strings.TrimSuffix(mapsURL, "/")}
}

// ReportMissing is called by the app when someone views an area none of our map files covers.
func (h *MapCoverageHandler) ReportMissing(w http.ResponseWriter, r *http.Request) {
	var req model.ReportMapMissingRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := model.ValidateCoordinates(req.Lat, req.Lng); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	country := strings.TrimSpace(req.Country)
	if len(country) > 64 {
		country = country[:64]
	}
	// Counted under the country's nearest big city, so one city is one request however often it is viewed.
	city, _ := mapbuild.NearestCity(country, req.Lat, req.Lng)
	if err := h.repo.RecordMissing(r.Context(), country, city.Name); err != nil {
		log.Printf("report missing map area error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to record map area")
		return
	}
	writeNoContent(w)
}

// DeleteMissing removes a city's request (admin console).
func (h *MapCoverageHandler) DeleteMissing(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request ID")
		return
	}
	if err := h.repo.DeleteMissing(r.Context(), id); err != nil {
		log.Printf("delete missing map area error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to delete map request")
		return
	}
	writeNoContent(w)
}

// ListMissing shows admins where people look outside our map, most viewed first.
func (h *MapCoverageHandler) ListMissing(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	areas, err := h.repo.ListMissing(r.Context())
	if err != nil {
		log.Printf("list missing map areas error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list map areas")
		return
	}
	writeJSON(w, http.StatusOK, areas)
}

// ListSources returns every hosted map file, on or off (admin console).
func (h *MapCoverageHandler) ListSources(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	sources, err := h.repo.ListSources(r.Context())
	if err != nil {
		log.Printf("list map sources error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list maps")
		return
	}
	// The console places city maps on the uncovered areas they serve.
	for i := range sources {
		if c, ok := mapbuild.FindCity(sources[i].Country, sources[i].City); ok && sources[i].City != "" {
			sources[i].Lat, sources[i].Lng = c.Lat, c.Lng
		}
	}
	writeJSON(w, http.StatusOK, sources)
}

// CreateSource adds a hosted map file; phones start using it on their next app start.
func (h *MapCoverageHandler) CreateSource(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	var req model.SaveMapSourceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	source, err := h.repo.CreateSource(r.Context(), req)
	if err != nil {
		log.Printf("create map source error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to add map")
		return
	}
	writeJSON(w, http.StatusCreated, source)
}

// UpdateSource changes a hosted map file: rename, new URL, raise the version, or turn it on/off.
func (h *MapCoverageHandler) UpdateSource(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid map ID")
		return
	}
	var req model.SaveMapSourceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	current, err := h.repo.GetSource(r.Context(), id)
	if errors.Is(err, repository.ErrMapSourceNotFound) {
		writeError(w, http.StatusNotFound, "map not found")
		return
	}
	if err != nil {
		log.Printf("get map source error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to update map")
		return
	}
	if req.Active && current.Status != model.MapStatusReady {
		writeError(w, http.StatusConflict, "only a ready map can be turned on")
		return
	}
	if err := h.repo.UpdateSource(r.Context(), id, req); err != nil {
		if errors.Is(err, repository.ErrMapSourceNotFound) {
			writeError(w, http.StatusNotFound, "map not found")
			return
		}
		log.Printf("update map source error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to update map")
		return
	}
	writeNoContent(w)
}

// DeleteSource removes a hosted map file.
func (h *MapCoverageHandler) DeleteSource(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid map ID")
		return
	}
	current, err := h.repo.GetSource(r.Context(), id)
	if errors.Is(err, repository.ErrMapSourceNotFound) {
		writeError(w, http.StatusNotFound, "map not found")
		return
	}
	if err != nil {
		log.Printf("get map source error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to delete map")
		return
	}
	if current.Status == model.MapStatusBuilding || current.Status == model.MapStatusQueued {
		writeError(w, http.StatusConflict, "the map is still building")
		return
	}
	if err := h.repo.DeleteSource(r.Context(), id); err != nil {
		log.Printf("delete map source error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to delete map")
		return
	}
	if current.File != "" {
		if err := h.builder.Remove(current.File); err != nil {
			log.Printf("remove map file %s: %v", current.File, err)
		}
	}
	writeNoContent(w)
}

// ListCountries lists the countries the server can build a map for (admin console).
func (h *MapCoverageHandler) ListCountries(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	writeJSON(w, http.StatusOK, mapbuild.Countries())
}

// ListCities lists a country's cities of 100,000+ people, biggest first (admin console).
func (h *MapCoverageHandler) ListCities(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	writeJSON(w, http.StatusOK, mapbuild.Cities(strings.ToUpper(chi.URLParam(r, "code"))))
}

// mapTarget is one map to estimate or build: a whole country, or a square around one of its cities.
type mapTarget struct {
	name    string
	country string
	city    string
	region  mapbuild.Region
}

// findTarget resolves a country and an optional city; the error is the message for a 400.
func findTarget(country, city string, sizeKm int) (mapTarget, string) {
	c, ok := mapbuild.Find(strings.ToUpper(strings.TrimSpace(country)))
	if !ok {
		return mapTarget{}, "unknown country"
	}
	if city == "" {
		return mapTarget{name: c.Name, country: c.Code, region: c.Region()}, ""
	}
	if sizeKm == 0 {
		sizeKm = model.MapCitySizeDefault
	}
	if sizeKm < model.MapCitySizeMin || sizeKm > model.MapCitySizeMax {
		return mapTarget{}, "size_km must be between 10 and 200"
	}
	ct, ok := mapbuild.FindCity(c.Code, city)
	if !ok {
		return mapTarget{}, "unknown city: " + city
	}
	return mapTarget{
		name:    ct.Name + ", " + c.Name,
		country: c.Code,
		city:    ct.Name,
		region:  mapbuild.CityRegion(c.Code, ct, sizeKm),
	}, ""
}

// EstimateMap tells the admin how big a country's or city's map would be before approving the build.
// It reads only the world build's index, no map data.
func (h *MapCoverageHandler) EstimateMap(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	var req model.MapEstimateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	t, msg := findTarget(req.Country, req.City, req.SizeKm)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	src, err := h.builder.LatestSource(r.Context())
	if err == nil {
		var est mapbuild.Estimate
		if est, err = h.builder.Estimate(r.Context(), t.region, src); err == nil {
			writeJSON(w, http.StatusOK, map[string]string{
				"country": t.country, "city": t.city, "name": t.name, "file_size": est.FileSize, "download": est.Download,
			})
			return
		}
	}
	log.Printf("estimate map %s error: %v", t.region.Key, err)
	writeError(w, http.StatusBadGateway, "could not reach the Protomaps world map")
}

// BuildMap is the first approval: the server builds the country's map, or one map per listed city,
// one after another in the background. The maps stay off until the admin turns each on (the second
// approval).
func (h *MapCoverageHandler) BuildMap(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	var req model.MapBuildRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	cities := req.Cities
	if len(cities) == 0 {
		cities = []string{""} // the whole country
	}
	targets := make([]mapTarget, len(cities))
	for i := range cities {
		t, msg := findTarget(req.Country, cities[i], req.SizeKm)
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		targets[i] = t
	}

	existing, err := h.repo.ListSources(r.Context())
	if err != nil {
		log.Printf("list map sources error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to start the build")
		return
	}
	for i := range existing {
		m := &existing[i]
		if m.Country != targets[0].country || m.Status == model.MapStatusFailed {
			continue
		}
		if m.City == "" {
			writeError(w, http.StatusConflict, m.Name+" already has a whole-country map")
			return
		}
		for j := range targets {
			if targets[j].city == m.City {
				writeError(w, http.StatusConflict, m.Name+" already has a map")
				return
			}
		}
	}

	h.mu.Lock()
	if h.building {
		h.mu.Unlock()
		writeError(w, http.StatusConflict, "other maps are building; try again when they are ready")
		return
	}
	h.building = true
	h.mu.Unlock()

	src, err := h.builder.LatestSource(r.Context())
	if err != nil {
		h.doneBuilding()
		log.Printf("map source error: %v", err)
		writeError(w, http.StatusBadGateway, "could not reach the Protomaps world map")
		return
	}
	sources := make([]*model.MapSource, len(targets))
	for i := range targets {
		status := model.MapStatusQueued
		if i == 0 {
			status = model.MapStatusBuilding
		}
		file := mapbuild.FileName(targets[i].region, src)
		sources[i], err = h.repo.AddBuild(r.Context(), model.NewMapBuild{
			Name: targets[i].name, Country: targets[i].country, City: targets[i].city,
			URL: h.mapsURL + "/" + file, File: file, Status: status,
		})
		if err != nil {
			log.Printf("start map build error: %v", err)
			h.doneBuilding()
			writeError(w, http.StatusInternalServerError, "failed to start the build")
			return
		}
	}
	// The builds outlive the request.
	go h.runBuilds(context.WithoutCancel(r.Context()), targets, src, sources)
	writeJSON(w, http.StatusCreated, sources)
}

func (h *MapCoverageHandler) doneBuilding() {
	h.mu.Lock()
	h.building = false
	h.mu.Unlock()
}

func (h *MapCoverageHandler) runBuilds(ctx context.Context, targets []mapTarget, src mapbuild.Source, sources []*model.MapSource) {
	defer h.doneBuilding()
	for i := range targets {
		key := targets[i].region.Key
		if i > 0 {
			if err := h.repo.MarkBuilding(ctx, sources[i].ID); err != nil {
				log.Printf("map build %s: %v", key, err)
			}
		}
		size, err := h.builder.Build(ctx, targets[i].region, src, sources[i].File)
		if err != nil {
			log.Printf("map build %s failed: %v", key, err)
			if err := h.repo.FailBuild(ctx, sources[i].ID, err.Error()); err != nil {
				log.Printf("map build %s: %v", key, err)
			}
			continue
		}
		area, err := json.Marshal(mapbuild.AppArea(targets[i].region))
		if err == nil {
			err = h.repo.FinishBuild(ctx, sources[i].ID, size, area)
		}
		if err != nil {
			log.Printf("map build %s: %v", key, err)
		}
	}
}

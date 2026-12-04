package handler_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/handler"
	"github.com/outsy/server/internal/mapbuild"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

type mockMapCoverageRepo struct {
	recorded  [][2]string
	countries []string
	created   []model.SaveMapSourceRequest
	sources   []model.MapSource
	// source is what GetSource returns; nil means not found
	source         *model.MapSource
	updated        int
	deleted        int
	deletedMissing int
	started        []model.NewMapBuild
	marked         int
	finished       chan int64
}

func (m *mockMapCoverageRepo) RecordMissing(ctx context.Context, country, city string) error {
	m.recorded = append(m.recorded, [2]string{country, city})
	m.countries = append(m.countries, country)
	return nil
}
func (m *mockMapCoverageRepo) DeleteMissing(ctx context.Context, id uuid.UUID) error {
	m.deletedMissing++
	return nil
}
func (m *mockMapCoverageRepo) ListMissing(ctx context.Context) ([]model.MapMissingArea, error) {
	return []model.MapMissingArea{{Country: "GB", City: "London", Hits: 3}}, nil
}
func (m *mockMapCoverageRepo) ListSources(ctx context.Context) ([]model.MapSource, error) {
	return m.sources, nil
}
func (m *mockMapCoverageRepo) ListAppMaps(ctx context.Context) ([]model.MapSource, error) {
	return nil, nil
}
func (m *mockMapCoverageRepo) GetSource(ctx context.Context, id uuid.UUID) (*model.MapSource, error) {
	if m.source == nil {
		return nil, repository.ErrMapSourceNotFound
	}
	return m.source, nil
}
func (m *mockMapCoverageRepo) CreateSource(ctx context.Context, req model.SaveMapSourceRequest) (*model.MapSource, error) {
	m.created = append(m.created, req)
	return &model.MapSource{ID: uuid.New(), Name: req.Name, URL: req.URL, Version: req.Version, Active: req.Active}, nil
}
func (m *mockMapCoverageRepo) UpdateSource(ctx context.Context, id uuid.UUID, req model.SaveMapSourceRequest) error {
	m.updated++
	return nil
}
func (m *mockMapCoverageRepo) DeleteSource(ctx context.Context, id uuid.UUID) error {
	m.deleted++
	return nil
}
func (m *mockMapCoverageRepo) AddBuild(ctx context.Context, b model.NewMapBuild) (*model.MapSource, error) {
	m.started = append(m.started, b)
	return &model.MapSource{ID: uuid.New(), Name: b.Name, URL: b.URL, Country: b.Country, City: b.City, Status: b.Status, File: b.File}, nil
}
func (m *mockMapCoverageRepo) MarkBuilding(ctx context.Context, id uuid.UUID) error {
	m.marked++
	return nil
}
func (m *mockMapCoverageRepo) FinishBuild(ctx context.Context, id uuid.UUID, sizeBytes int64, area []byte) error {
	m.finished <- sizeBytes
	return nil
}
func (m *mockMapCoverageRepo) FailBuild(ctx context.Context, id uuid.UUID, reason string) error {
	return nil
}
func (m *mockMapCoverageRepo) FailInterruptedBuilds(ctx context.Context) ([]string, error) {
	return nil, nil
}

// fakeBuilder builds instantly once release is closed.
type fakeBuilder struct {
	release chan struct{}
	removed []string
}

func (f *fakeBuilder) LatestSource(ctx context.Context) (mapbuild.Source, error) {
	return mapbuild.Source{URL: "https://build.example.com/20261202.pmtiles", Key: "20261202"}, nil
}
func (f *fakeBuilder) Estimate(ctx context.Context, r mapbuild.Region, src mapbuild.Source) (mapbuild.Estimate, error) {
	return mapbuild.Estimate{FileSize: "2.5 GB", Download: "2.7 GB"}, nil
}
func (f *fakeBuilder) Build(ctx context.Context, r mapbuild.Region, src mapbuild.Source, fileName string) (int64, error) {
	<-f.release
	return 42, nil
}
func (f *fakeBuilder) Remove(fileName string) error {
	f.removed = append(f.removed, fileName)
	return nil
}

func adminJSON(method, url, body string) *http.Request {
	return handler.WithTestAdmin(httptest.NewRequest(method, url, bytes.NewBufferString(body)))
}

func withID(req *http.Request) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", uuid.NewString())
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func TestReportMissing_CountsUnderNearestCity(t *testing.T) {
	repo := &mockMapCoverageRepo{}
	h := handler.NewMapCoverageHandler(repo, nil, "")

	// Two points in and near London, and one by Manchester
	for _, body := range []string{`{"lat":51.5,"lng":-0.12,"country":"GB"}`, `{"lat":51.6,"lng":0.1,"country":"GB"}`, `{"lat":53.47,"lng":-2.25,"country":"GB"}`} {
		rec := httptest.NewRecorder()
		h.ReportMissing(rec, handler.WithTestAppEntity(httptest.NewRequest(http.MethodPost, "/map/missing", bytes.NewBufferString(body)), "person", uuid.New()))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body)
		}
	}
	want := [][2]string{{"GB", "London"}, {"GB", "London"}, {"GB", "Manchester"}}
	if !reflect.DeepEqual(repo.recorded, want) {
		t.Fatalf("expected %v, got %v", want, repo.recorded)
	}
}

func TestDeleteMissing_AdminOnly(t *testing.T) {
	repo := &mockMapCoverageRepo{}
	h := handler.NewMapCoverageHandler(repo, nil, "")

	rec := httptest.NewRecorder()
	h.DeleteMissing(rec, handler.WithTestAppEntity(withID(httptest.NewRequest(http.MethodDelete, "/map/missing/x", nil)), "person", uuid.New()))
	if rec.Code != http.StatusForbidden || repo.deletedMissing != 0 {
		t.Fatalf("app user: expected 403 and nothing deleted, got %d, %d deleted", rec.Code, repo.deletedMissing)
	}

	rec = httptest.NewRecorder()
	h.DeleteMissing(rec, handler.WithTestAdmin(withID(httptest.NewRequest(http.MethodDelete, "/map/missing/x", nil))))
	if rec.Code != http.StatusOK || repo.deletedMissing != 1 {
		t.Fatalf("admin: expected 200 and one deleted, got %d, %d deleted", rec.Code, repo.deletedMissing)
	}
}

func TestReportMissing_InvalidCoordinates(t *testing.T) {
	repo := &mockMapCoverageRepo{}
	h := handler.NewMapCoverageHandler(repo, nil, "")

	req := httptest.NewRequest(http.MethodPost, "/map/missing", bytes.NewBufferString(`{"lat":95,"lng":10}`))
	rec := httptest.NewRecorder()
	h.ReportMissing(rec, handler.WithTestAppEntity(req, "person", uuid.New()))

	if rec.Code != http.StatusBadRequest || len(repo.recorded) != 0 {
		t.Fatalf("expected 400 and nothing recorded, got %d %v", rec.Code, repo.recorded)
	}
}

func TestListMissing_AdminOnly(t *testing.T) {
	h := handler.NewMapCoverageHandler(&mockMapCoverageRepo{}, nil, "")

	rec := httptest.NewRecorder()
	h.ListMissing(rec, handler.WithTestAppEntity(httptest.NewRequest(http.MethodGet, "/map/missing", nil), "person", uuid.New()))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("app user: expected 403, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ListMissing(rec, handler.WithTestAdmin(httptest.NewRequest(http.MethodGet, "/map/missing", nil)))
	if rec.Code != http.StatusOK {
		t.Fatalf("admin: expected 200, got %d", rec.Code)
	}
}

func TestReportMissing_KeepsCountry(t *testing.T) {
	repo := &mockMapCoverageRepo{}
	h := handler.NewMapCoverageHandler(repo, nil, "")

	req := httptest.NewRequest(http.MethodPost, "/map/missing", bytes.NewBufferString(`{"lat":41.9,"lng":12.5,"country":" Italy "}`))
	rec := httptest.NewRecorder()
	h.ReportMissing(rec, handler.WithTestAppEntity(req, "person", uuid.New()))

	if len(repo.countries) != 1 || repo.countries[0] != "Italy" {
		t.Fatalf("expected country Italy, got %v", repo.countries)
	}
}

func TestMapSources_AdminOnly(t *testing.T) {
	h := handler.NewMapCoverageHandler(&mockMapCoverageRepo{}, nil, "")

	rec := httptest.NewRecorder()
	h.ListSources(rec, handler.WithTestAppEntity(httptest.NewRequest(http.MethodGet, "/map/sources", nil), "person", uuid.New()))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("app user list: expected 403, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	body := bytes.NewBufferString(`{"name":"Italy","url":"https://maps.example.com/italy.pmtiles","version":1,"active":true}`)
	h.CreateSource(rec, handler.WithTestAppEntity(httptest.NewRequest(http.MethodPost, "/map/sources", body), "person", uuid.New()))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("app user create: expected 403, got %d", rec.Code)
	}
}

func TestCreateSource_Validates(t *testing.T) {
	cases := map[string]string{
		"no name":     `{"name":" ","url":"https://maps.example.com/italy.pmtiles","version":1,"active":true}`,
		"bad url":     `{"name":"Italy","url":"maps.example.com/italy.pmtiles","version":1,"active":true}`,
		"bad version": `{"name":"Italy","url":"https://maps.example.com/italy.pmtiles","version":0,"active":true}`,
	}
	for name, body := range cases {
		repo := &mockMapCoverageRepo{}
		h := handler.NewMapCoverageHandler(repo, nil, "")
		rec := httptest.NewRecorder()
		h.CreateSource(rec, handler.WithTestAdmin(httptest.NewRequest(http.MethodPost, "/map/sources", bytes.NewBufferString(body))))
		if rec.Code != http.StatusBadRequest || len(repo.created) != 0 {
			t.Errorf("%s: expected 400 and nothing created, got %d", name, rec.Code)
		}
	}
}

func TestCreateSource_TrimsAndSaves(t *testing.T) {
	repo := &mockMapCoverageRepo{}
	h := handler.NewMapCoverageHandler(repo, nil, "")
	body := bytes.NewBufferString(`{"name":" Italy ","url":" https://maps.example.com/italy.pmtiles ","version":1,"active":true}`)
	rec := httptest.NewRecorder()
	h.CreateSource(rec, handler.WithTestAdmin(httptest.NewRequest(http.MethodPost, "/map/sources", body)))

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body)
	}
	if repo.created[0].Name != "Italy" || repo.created[0].URL != "https://maps.example.com/italy.pmtiles" {
		t.Fatalf("expected trimmed fields, got %+v", repo.created[0])
	}
}

func TestUpdateSource_NotFound(t *testing.T) {
	h := handler.NewMapCoverageHandler(&mockMapCoverageRepo{}, nil, "")
	rec := httptest.NewRecorder()
	h.UpdateSource(rec, withID(adminJSON(http.MethodPut, "/map/sources/x", `{"name":"Italy","url":"https://maps.example.com/italy.pmtiles","version":2,"active":true}`)))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestUpdateSource_OnlyReadyMapsTurnOn(t *testing.T) {
	repo := &mockMapCoverageRepo{source: &model.MapSource{Status: model.MapStatusBuilding}}
	h := handler.NewMapCoverageHandler(repo, nil, "")
	rec := httptest.NewRecorder()
	h.UpdateSource(rec, withID(adminJSON(http.MethodPut, "/map/sources/x", `{"name":"Italy","url":"https://maps.example.com/italy.pmtiles","version":1,"active":true}`)))
	if rec.Code != http.StatusConflict || repo.updated != 0 {
		t.Fatalf("expected 409 and no update, got %d (%d updates)", rec.Code, repo.updated)
	}

	repo.source.Status = model.MapStatusReady
	rec = httptest.NewRecorder()
	h.UpdateSource(rec, withID(adminJSON(http.MethodPut, "/map/sources/x", `{"name":"Italy","url":"https://maps.example.com/italy.pmtiles","version":1,"active":true}`)))
	if rec.Code != http.StatusOK || repo.updated != 1 {
		t.Fatalf("ready map: expected 200 and an update, got %d (%d updates)", rec.Code, repo.updated)
	}
}

func TestDeleteSource_RemovesBuiltFile(t *testing.T) {
	b := &fakeBuilder{}
	repo := &mockMapCoverageRepo{source: &model.MapSource{Status: model.MapStatusBuilding, File: "gb-20261202.pmtiles"}}
	h := handler.NewMapCoverageHandler(repo, b, "")

	rec := httptest.NewRecorder()
	h.DeleteSource(rec, withID(adminJSON(http.MethodDelete, "/map/sources/x", "")))
	if rec.Code != http.StatusConflict || repo.deleted != 0 {
		t.Fatalf("building: expected 409 and nothing deleted, got %d", rec.Code)
	}

	repo.source.Status = model.MapStatusReady
	rec = httptest.NewRecorder()
	h.DeleteSource(rec, withID(adminJSON(http.MethodDelete, "/map/sources/x", "")))
	if rec.Code != http.StatusOK || len(b.removed) != 1 || b.removed[0] != "gb-20261202.pmtiles" {
		t.Fatalf("ready: expected 200 and the file removed, got %d %v", rec.Code, b.removed)
	}
}

func TestBuildMap(t *testing.T) {
	b := &fakeBuilder{release: make(chan struct{})}
	repo := &mockMapCoverageRepo{finished: make(chan int64, 1)}
	h := handler.NewMapCoverageHandler(repo, b, "https://api.example.com/maps/")

	rec := httptest.NewRecorder()
	h.BuildMap(rec, adminJSON(http.MethodPost, "/map/builds", `{"country":"XX"}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown country: expected 400, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.BuildMap(rec, adminJSON(http.MethodPost, "/map/builds", `{"country":"gb"}`))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body)
	}
	if len(repo.started) != 1 || repo.started[0].URL != "https://api.example.com/maps/gb-20261202.pmtiles" {
		t.Fatalf("expected the build's public URL, got %v", repo.started)
	}

	// One build at a time
	rec = httptest.NewRecorder()
	h.BuildMap(rec, adminJSON(http.MethodPost, "/map/builds", `{"country":"FR"}`))
	if rec.Code != http.StatusConflict {
		t.Fatalf("second build: expected 409, got %d", rec.Code)
	}

	close(b.release)
	if size := <-repo.finished; size != 42 {
		t.Fatalf("expected the build marked ready with its size, got %d", size)
	}
}

func TestBuildMap_CountryAlreadyHasMap(t *testing.T) {
	repo := &mockMapCoverageRepo{sources: []model.MapSource{{Country: "GB", Status: model.MapStatusReady}}}
	h := handler.NewMapCoverageHandler(repo, &fakeBuilder{}, "")
	rec := httptest.NewRecorder()
	h.BuildMap(rec, adminJSON(http.MethodPost, "/map/builds", `{"country":"GB"}`))
	if rec.Code != http.StatusConflict || len(repo.started) != 0 {
		t.Fatalf("expected 409 and no build, got %d", rec.Code)
	}
}

func TestBuildMap_CitiesOneAfterAnother(t *testing.T) {
	b := &fakeBuilder{release: make(chan struct{})}
	repo := &mockMapCoverageRepo{finished: make(chan int64, 2)}
	h := handler.NewMapCoverageHandler(repo, b, "https://api.example.com/maps")

	rec := httptest.NewRecorder()
	h.BuildMap(rec, adminJSON(http.MethodPost, "/map/builds", `{"country":"GB","cities":["Atlantis"]}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown city: expected 400, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.BuildMap(rec, adminJSON(http.MethodPost, "/map/builds", `{"country":"GB","cities":["London"],"size_km":500}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("size out of range: expected 400, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.BuildMap(rec, adminJSON(http.MethodPost, "/map/builds", `{"country":"GB","cities":["London","Birmingham"]}`))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body)
	}
	if len(repo.started) != 2 {
		t.Fatalf("expected one map per city, got %d", len(repo.started))
	}
	london, birmingham := repo.started[0], repo.started[1]
	if london.Name != "London, United Kingdom" || london.City != "London" || london.Status != model.MapStatusBuilding ||
		london.URL != "https://api.example.com/maps/gb-london-50km-20261202.pmtiles" {
		t.Fatalf("unexpected first build %+v", london)
	}
	if birmingham.Status != model.MapStatusQueued {
		t.Fatalf("expected the second city queued, got %q", birmingham.Status)
	}

	close(b.release)
	<-repo.finished
	<-repo.finished
	if repo.marked != 1 {
		t.Fatalf("expected the queued city moved to building once, got %d", repo.marked)
	}
}

func TestBuildMap_CityConflicts(t *testing.T) {
	repo := &mockMapCoverageRepo{sources: []model.MapSource{
		{Name: "London, United Kingdom", Country: "GB", City: "London", Status: model.MapStatusReady},
		{Name: "Israel", Country: "IL", Status: model.MapStatusReady},
	}}
	h := handler.NewMapCoverageHandler(repo, &fakeBuilder{}, "")
	for _, body := range []string{
		`{"country":"GB","cities":["Leeds","London"]}`, // London has a map
		`{"country":"IL","cities":["Haifa"]}`,          // the whole country has a map
	} {
		rec := httptest.NewRecorder()
		h.BuildMap(rec, adminJSON(http.MethodPost, "/map/builds", body))
		if rec.Code != http.StatusConflict {
			t.Fatalf("%s: expected 409, got %d", body, rec.Code)
		}
	}
	if len(repo.started) != 0 {
		t.Fatalf("expected no build, got %d", len(repo.started))
	}
}

package mapbuild

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/paulmach/orb/geojson"
	"github.com/protomaps/go-pmtiles/pmtiles"
)

const (
	// Zoom 16-17 are drawn by stretching 15 in the app, so deeper data would only cost storage.
	maxZoom = 15
	// The pmtiles CLI defaults: 4 parallel downloads, up to 5% extra bytes to merge nearby requests.
	downloadThreads = 4
	overfetch       = 0.05
	buildsListURL   = "https://build-metadata.protomaps.dev/builds.json"
	buildsBaseURL   = "https://build.protomaps.com/"
)

// Builder cuts countries out of the Protomaps world build into Dir.
type Builder struct {
	// Dir holds the built files; the server serves it at /maps/.
	Dir string
	// SourceURL pins the world build to read from; empty means the newest Protomaps daily build.
	SourceURL string
}

// Source is the world build a map is cut from.
type Source struct {
	URL string
	// Key names the build ("20261124"); it goes into the file name so each rebuild gets a new URL.
	Key string
}

// Estimate is what building a country would cost, from a dry run that reads only the world build's index.
type Estimate struct {
	// FileSize is the size of the built file on our disk ("1.2 GB").
	FileSize string `json:"file_size"`
	// Download is how much is read from Protomaps to build it.
	Download string `json:"download"`
}

// LatestSource returns the world build to cut from.
func (b *Builder) LatestSource(ctx context.Context) (Source, error) {
	if b.SourceURL != "" {
		return Source{URL: b.SourceURL, Key: strings.TrimSuffix(path.Base(b.SourceURL), ".pmtiles")}, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, buildsListURL, nil)
	if err != nil {
		return Source{}, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Source{}, fmt.Errorf("list protomaps builds: %w", err)
	}
	defer resp.Body.Close()
	var builds []struct {
		Key string `json:"key"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&builds); err != nil {
		return Source{}, fmt.Errorf("read protomaps builds: %w", err)
	}
	if len(builds) == 0 {
		return Source{}, fmt.Errorf("no protomaps builds listed")
	}
	sort.Slice(builds, func(i, j int) bool { return builds[i].Key < builds[j].Key })
	key := builds[len(builds)-1].Key
	return Source{URL: buildsBaseURL + key, Key: strings.TrimSuffix(key, ".pmtiles")}, nil
}

// FileName is the built file for a region and world build: "gb-london-20261124.pmtiles".
func FileName(r Region, src Source) string {
	return r.Key + "-" + src.Key + ".pmtiles"
}

var transferredRe = regexp.MustCompile(`Extract transferred (.+) \(overfetch .*\) for an archive size of (.+)`)

// Estimate runs a dry run: it reads only the index of the world build, no map data.
func (b *Builder) Estimate(ctx context.Context, r Region, src Source) (Estimate, error) {
	var out bytes.Buffer
	if err := b.extract(ctx, r, src, "", log.New(&out, "", 0), true); err != nil {
		return Estimate{}, err
	}
	m := transferredRe.FindStringSubmatch(out.String())
	if m == nil {
		return Estimate{}, fmt.Errorf("dry run gave no size")
	}
	return Estimate{FileSize: strings.TrimSpace(m[2]), Download: strings.TrimSpace(m[1])}, nil
}

// Build writes the region's file into Dir and returns its size in bytes. The file appears under its
// final name only when complete, so phones never read a half-written map.
func (b *Builder) Build(ctx context.Context, r Region, src Source, fileName string) (int64, error) {
	if err := os.MkdirAll(b.Dir, 0o755); err != nil {
		return 0, fmt.Errorf("create maps dir: %w", err)
	}
	final := filepath.Join(b.Dir, fileName)
	part := final + ".part"
	logger := log.New(log.Writer(), "map build "+r.Key+": ", log.LstdFlags)
	start := time.Now()
	if err := b.extract(ctx, r, src, part, logger, false); err != nil {
		os.Remove(part)
		return 0, err
	}
	if err := os.Rename(part, final); err != nil {
		os.Remove(part)
		return 0, fmt.Errorf("finish map file: %w", err)
	}
	info, err := os.Stat(final)
	if err != nil {
		return 0, fmt.Errorf("stat map file: %w", err)
	}
	logger.Printf("done in %v, %d bytes", time.Since(start).Round(time.Second), info.Size())
	return info.Size(), nil
}

// Remove deletes a built file.
func (b *Builder) Remove(fileName string) error {
	err := os.Remove(filepath.Join(b.Dir, filepath.Base(fileName)))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// extract cuts the region's exact outline (not its bounding box) out of the world build, so only
// tiles over it are downloaded and stored.
func (b *Builder) extract(ctx context.Context, r Region, src Source, output string, logger *log.Logger, dryRun bool) error {
	region, err := os.CreateTemp("", "outsy-region-*.geojson")
	if err != nil {
		return fmt.Errorf("create region file: %w", err)
	}
	defer os.Remove(region.Name())
	data, err := json.Marshal(geojson.NewFeature(r.Area))
	if err != nil {
		region.Close()
		return fmt.Errorf("encode region: %w", err)
	}
	if _, err := region.Write(data); err != nil {
		region.Close()
		return fmt.Errorf("write region file: %w", err)
	}
	region.Close()

	if err := pmtiles.Extract(ctx, logger, "", src.URL, -1, maxZoom, region.Name(), "", output, downloadThreads, overfetch, dryRun); err != nil {
		return fmt.Errorf("extract %s: %w", r.Key, err)
	}
	return nil
}

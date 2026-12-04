package filestore

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Store struct {
	baseDir string
}

func New(baseDir string) *Store {
	return &Store{baseDir: baseDir}
}

// SaveFile writes data from r to baseDir/subpath and returns the public URL path.
func (s *Store) SaveFile(subpath string, r io.Reader) (string, error) {
	fullPath := filepath.Join(s.baseDir, subpath)

	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return "", fmt.Errorf("create dir: %w", err)
	}

	f, err := os.Create(fullPath)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, r); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}

	return "/files/" + subpath, nil
}

// DeleteFile removes the file at baseDir/subpath.
func (s *Store) DeleteFile(subpath string) error {
	return os.Remove(filepath.Join(s.baseDir, subpath))
}

// DeleteURL removes the file behind a public URL path returned by SaveFile ("/files/..."),
// e.g. a photo of a deleted account. URLs that don't point into this store are ignored.
func (s *Store) DeleteURL(urlPath string) error {
	sub, ok := strings.CutPrefix(urlPath, "/files/")
	if !ok || strings.Contains(sub, "..") {
		return nil
	}
	return s.DeleteFile(sub)
}

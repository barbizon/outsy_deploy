package model_test

import (
	"testing"

	"github.com/outsy/server/internal/model"
)

func TestNormalizePhone(t *testing.T) {
	model.SetDefaultPhoneRegion("IL")
	valid := map[string]string{
		"0542355525":         "+972542355525",
		"054-235-5525":       "+972542355525",
		"+972 54 235 5525":   "+972542355525",
		"972542355525":       "+972542355525",
		" +972-54-235-5525 ": "+972542355525",
		"+7 912 345-67-89":   "+79123456789",
		"+39 312 345 6789":   "+393123456789",
	}
	for in, want := range valid {
		got, err := model.NormalizePhone(in)
		if err != nil || got != want {
			t.Errorf("NormalizePhone(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"1", "abc", ""} {
		if _, err := model.NormalizePhone(in); err == nil {
			t.Errorf("NormalizePhone(%q) expected error", in)
		}
	}
}

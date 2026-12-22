package model

import (
	"testing"
	"time"
)

func TestIsAdult(t *testing.T) {
	today := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	for born, want := range map[string]bool{"2008-12-22": true, "2008-12-23": false, "1990-01-01": true, "2020-05-05": false} {
		if got, err := IsAdult(born, today); err != nil || got != want {
			t.Errorf("%s: got %v, %v", born, got, err)
		}
	}
	if _, err := IsAdult("22/12/2008", today); err == nil {
		t.Error("a wrong date must be refused")
	}
}

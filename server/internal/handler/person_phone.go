package handler

import (
	"context"
	"log"
	"strings"

	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/repository"
)

// findPersonsByPhone looks persons up by the hash of the normalized phone and, when none
// match, by the legacy hash of the phone exactly as typed (older accounts, notably
// phone-protected ones, only stored that). Legacy matches are upgraded to the normalized hash.
func findPersonsByPhone(ctx context.Context, repo repository.PersonRepository, rawPhone, normalized string) ([]model.Person, error) {
	hash := model.HashPhone(normalized)
	persons, err := repo.FindByPhoneHash(ctx, hash)
	if err != nil || len(persons) > 0 {
		return persons, err
	}

	legacyHash := model.HashPhone(strings.TrimSpace(rawPhone))
	if legacyHash == hash {
		return nil, nil
	}
	persons, err = repo.FindByPhoneHash(ctx, legacyHash)
	if err != nil {
		return nil, err
	}
	for _, p := range persons {
		if err := repo.UpgradePhoneHash(ctx, p.ID, normalized, hash); err != nil {
			log.Printf("upgrade phone hash for person %s: %v", p.ID, err)
		}
	}
	return persons, nil
}

// personWithEmail returns the person whose email equals email (trimmed, case-insensitive).
func personWithEmail(persons []model.Person, email string) *model.Person {
	email = strings.TrimSpace(email)
	for i := range persons {
		if strings.EqualFold(strings.TrimSpace(persons[i].Email), email) {
			return &persons[i]
		}
	}
	return nil
}

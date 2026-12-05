package model

import (
	"time"

	"github.com/google/uuid"
)

type BlockRequest struct {
	PersonID uuid.UUID `json:"person_id"`
}

// BlockedPerson is one line of "People you blocked".
type BlockedPerson struct {
	PersonID  uuid.UUID `json:"person_id"`
	Name      string    `json:"name"`
	PhotoURL  string    `json:"photo_url"`
	CreatedAt time.Time `json:"created_at"`
}

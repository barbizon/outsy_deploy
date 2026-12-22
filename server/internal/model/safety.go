package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// TermsVersion is the Terms version people have to accept. Raise it together with the texts in the app.
const TermsVersion = 1

// MinAge is the youngest a person using OUTSY may be.
const MinAge = 18

// IsAdult tells whether someone born on birthDate (YYYY-MM-DD) is at least MinAge today.
func IsAdult(birthDate string, today time.Time) (bool, error) {
	born, err := time.Parse(time.DateOnly, birthDate)
	if err != nil || born.Year() < 1900 {
		return false, errors.New("invalid birth date")
	}
	y, m, d := today.Date()
	return !born.AddDate(MinAge, 0, 0).After(time.Date(y, m, d, 0, 0, 0, 0, time.UTC)), nil
}

// ConsentRequest: the person says when they were born and accepts the Terms.
type ConsentRequest struct {
	BirthDate    string `json:"birth_date"`
	TermsVersion int    `json:"terms_version"`
}

// Report kinds.
const (
	ReportByUser  = "user"
	ReportByCheck = "check"
	ReportPhoto   = "photo"
)

// ReportReasons are the reasons the app offers; true marks the urgent ones.
var ReportReasons = map[string]bool{
	"danger": true, "minor": true,
	"private": false, "scam": false, "inappropriate": false, "spam": false, "copyright": false,
}

type CreateReportRequest struct {
	Reason   string     `json:"reason"`
	SpotID   *uuid.UUID `json:"spot_id"`
	PersonID *uuid.UUID `json:"person_id"`
}

func (r *CreateReportRequest) Validate() error {
	if _, ok := ReportReasons[r.Reason]; !ok {
		return errors.New("unknown reason")
	}
	if r.SpotID == nil && r.PersonID == nil {
		return errors.New("spot_id or person_id is required")
	}
	return nil
}

// Report is one thing for the team to look at.
type Report struct {
	ID           uuid.UUID  `json:"id"`
	Kind         string     `json:"kind"`
	Reason       string     `json:"reason"`
	Urgent       bool       `json:"urgent"`
	ReporterID   *uuid.UUID `json:"reporter_id"`
	ReporterName string     `json:"reporter_name"`
	SpotID       *uuid.UUID `json:"spot_id"`
	PersonID     *uuid.UUID `json:"person_id"`
	SpotTitle    string     `json:"spot_title"`
	PersonName   string     `json:"person_name"`
	Content      string     `json:"content"`
	PhotoURL     string     `json:"photo_url"`
	SpotHeld     bool       `json:"spot_held"`
	PersonLocked bool       `json:"person_locked"`
	CreatedAt    time.Time  `json:"created_at"`
	Outcome      string     `json:"outcome"`
	HandledBy    string     `json:"handled_by"`
	HandledAt    *time.Time `json:"handled_at"`
}

// What the team can do with a report.
const (
	ActionDismiss      = "dismiss"
	ActionRemoveSpot   = "remove_spot"
	ActionLockPerson   = "lock_person"
	ActionApprovePhoto = "approve_photo"
	ActionRejectPhoto  = "reject_photo"
)

// SafetySettings are edited in the console.
type SafetySettings struct {
	// RefuseWords, ReviewWords: one word or phrase per line.
	RefuseWords string `json:"refuse_words"`
	ReviewWords string `json:"review_words"`
	// HideAfter is how many different people report a spot before it is hidden.
	HideAfter int `json:"hide_after"`
	// AlertEmail gets urgent reports and held spots; empty: no email.
	AlertEmail string `json:"alert_email"`
	// RequireTerms: posting needs 18+ and the current Terms. Turn on once people have the app that asks.
	RequireTerms bool `json:"require_terms"`
}

func (s *SafetySettings) Validate() error {
	if s.HideAfter < 1 {
		return errors.New("hide after at least 1 report")
	}
	return validateEmail(s.AlertEmail)
}

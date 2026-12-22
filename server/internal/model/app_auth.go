package model

import (
	"errors"

	"github.com/google/uuid"
)

type AppAuthRequest struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	Role           string `json:"role"`
	PhoneProtected bool   `json:"phone_protected"`
	HidePhone      bool   `json:"hide_phone"`
	HideEmail      bool   `json:"hide_email"`
	// BirthDate (YYYY-MM-DD) and TermsVersion come with a new account; the date is checked and not kept.
	BirthDate    string `json:"birth_date"`
	TermsVersion int    `json:"terms_version"`
}

func (r *AppAuthRequest) Validate() error {
	if r.Email == "" {
		return errors.New("email is required")
	}
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	if err := validatePhone(r.Phone); err != nil {
		return err
	}
	if r.Role != "person" {
		return errors.New("role must be \"person\"")
	}
	return nil
}

type AppVerifyRequest struct {
	Email string `json:"email"`
	Phone string `json:"phone"`
	Role  string `json:"role"`
	Code  string `json:"code"`
}

func (r *AppVerifyRequest) Validate() error {
	if r.Email == "" {
		return errors.New("email is required")
	}
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	if err := validatePhone(r.Phone); err != nil {
		return err
	}
	if r.Role != "person" {
		return errors.New("role must be \"person\"")
	}
	if r.Code == "" {
		return errors.New("code is required")
	}
	if len(r.Code) != 6 {
		return errors.New("code must be 6 digits")
	}
	return nil
}

type AppTokenResponse struct {
	Token    string    `json:"token"`
	EntityID uuid.UUID `json:"entity_id"`
	Role     string    `json:"role"`
}

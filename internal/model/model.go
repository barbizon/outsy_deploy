package model

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// HashPhone returns the hex-encoded SHA-256 hash of a phone number.
func HashPhone(phone string) string {
	h := sha256.Sum256([]byte(strings.TrimSpace(phone)))
	return hex.EncodeToString(h[:])
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func validateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("name is required")
	}
	if len(name) > 100 {
		return errors.New("name must be 100 characters or less")
	}
	return nil
}

func validatePhone(phone string) error {
	if strings.TrimSpace(phone) == "" {
		return errors.New("phone is required")
	}
	if len(phone) > 20 {
		return errors.New("phone must be 20 characters or less")
	}
	return nil
}

func validateEmail(email string) error {
	if email == "" {
		return nil // optional
	}
	if len(email) > 254 {
		return errors.New("email must be 254 characters or less")
	}
	if !emailRegex.MatchString(email) {
		return errors.New("invalid email format")
	}
	return nil
}

func validateText(field, value string, maxLen int) error {
	if len(value) > maxLen {
		return errors.New(field + " is too long")
	}
	return nil
}

func ValidateCoordinates(lat, lng float64) error {
	if lat < -90 || lat > 90 {
		return errors.New("lat must be between -90 and 90")
	}
	if lng < -180 || lng > 180 {
		return errors.New("lng must be between -180 and 180")
	}
	return nil
}

// MaskPhone masks a phone number: "+1234567890" → "+12****7890"
func MaskPhone(phone string) string {
	if len(phone) <= 6 {
		return "****"
	}
	return phone[:3] + "****" + phone[len(phone)-4:]
}

// MaskEmail masks an email: "john@example.com" → "j***@example.com"
func MaskEmail(email string) string {
	if email == "" {
		return ""
	}
	at := strings.Index(email, "@")
	if at <= 0 {
		return "****"
	}
	return string(email[0]) + "***" + email[at:]
}

// --- Domain models ---

type Spot struct {
	ID           uuid.UUID       `json:"id"`
	OwnerID      *uuid.UUID      `json:"owner_id,omitempty"`
	Name         string          `json:"name"`
	Phone        string          `json:"phone"`
	Email        string          `json:"email"`
	Title        string          `json:"title"`
	Message      string          `json:"message"`
	Active       bool            `json:"active"`
	Lat          *float64        `json:"lat,omitempty"`
	Lng          *float64        `json:"lng,omitempty"`
	PhotoURL     string          `json:"photo_url"`
	WorkingHours json.RawMessage `json:"working_hours,omitempty"`
	ActivityType string          `json:"activity_type"`
	EventStart   *time.Time      `json:"event_start,omitempty"`
	EventEnd     *time.Time      `json:"event_end,omitempty"`
	ArchivedAt   *time.Time      `json:"archived_at,omitempty"`
	UpdatedAt    time.Time       `json:"updated_at"`
	CreatedAt    time.Time       `json:"created_at"`
}

type SpotNearby struct {
	ID           uuid.UUID       `json:"id"`
	Name         string          `json:"name"`
	OwnerName    string          `json:"owner_name"`
	Phone        string          `json:"phone"`
	Email        string          `json:"email"`
	Title        string          `json:"title"`
	Message      string          `json:"message"`
	Active       bool            `json:"active"`
	Lat          float64         `json:"lat"`
	Lng          float64         `json:"lng"`
	Distance     float64         `json:"distance_km"`
	PhotoURL     string          `json:"photo_url"`
	OwnerPhotoURL string         `json:"owner_photo_url"`
	WorkingHours json.RawMessage `json:"working_hours,omitempty"`
	ActivityType string          `json:"activity_type"`
	EventStart   *time.Time      `json:"event_start,omitempty"`
	EventEnd     *time.Time      `json:"event_end,omitempty"`
}

type Person struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Phone          string    `json:"phone"`
	Email          string    `json:"email"`
	PhotoURL       string    `json:"photo_url"`
	Locked         bool      `json:"locked"`
	HidePhone      bool      `json:"hide_phone"`
	HideEmail      bool      `json:"hide_email"`
	PhoneProtected bool      `json:"phone_protected"`
	CreatedAt      time.Time `json:"created_at"`
}

type Signal struct {
	ID              uuid.UUID `json:"id"`
	PersonID        uuid.UUID `json:"person_id"`
	SpotID         uuid.UUID `json:"spot_id"`
	Lat             float64   `json:"lat"`
	Lng             float64   `json:"lng"`
	Message         string    `json:"message"`
	DurationMinutes int       `json:"duration_minutes"`
	ScheduleDate    *string   `json:"schedule_date,omitempty"`
	ScheduleEndDate *string   `json:"schedule_end_date,omitempty"`
	ScheduleStart   *string   `json:"schedule_start,omitempty"`
	ScheduleEnd     *string   `json:"schedule_end,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	ExpiresAt       time.Time `json:"expires_at"`
	Active          bool      `json:"active"`
}

type SignalListItem struct {
	ID              uuid.UUID `json:"id"`
	PersonID        uuid.UUID `json:"person_id"`
	PersonName      string    `json:"person_name"`
	PersonPhone     string    `json:"person_phone"`
	PersonPhotoURL  string    `json:"person_photo_url"`
	Lat             float64   `json:"lat"`
	Lng             float64   `json:"lng"`
	Message         string    `json:"message"`
	ScheduleDate    *string   `json:"schedule_date,omitempty"`
	ScheduleEndDate *string   `json:"schedule_end_date,omitempty"`
	ScheduleStart   *string   `json:"schedule_start,omitempty"`
	ScheduleEnd     *string   `json:"schedule_end,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	ExpiresAt       time.Time `json:"expires_at"`
}

// --- Request types ---

type RegisterSpotRequest struct {
	Name         string          `json:"name"`
	Phone        string          `json:"phone"`
	Email        string          `json:"email"`
	Title        string          `json:"title"`
	Message      string          `json:"message"`
	WorkingHours json.RawMessage `json:"working_hours,omitempty"`
	OwnerID      uuid.UUID       `json:"owner_id,omitempty"`
	ActivityType string          `json:"activity_type"`
	EventStart   *time.Time      `json:"event_start,omitempty"`
	EventEnd     *time.Time      `json:"event_end,omitempty"`
}

type CreateActivityRequest struct {
	Title        string          `json:"title"`
	Message      string          `json:"message"`
	WorkingHours json.RawMessage `json:"working_hours,omitempty"`
	ActivityType string          `json:"activity_type"`
	EventStart   *time.Time      `json:"event_start,omitempty"`
	EventEnd     *time.Time      `json:"event_end,omitempty"`
}

func (r *CreateActivityRequest) Validate() error {
	if err := validateText("title", r.Title, 200); err != nil {
		return err
	}
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("title is required")
	}
	if err := validateText("message", r.Message, 1000); err != nil {
		return err
	}
	// Default to "moving" if empty
	if r.ActivityType == "" {
		r.ActivityType = "moving"
	}
	if r.ActivityType != "static" && r.ActivityType != "moving" {
		return errors.New("activity_type must be 'static' or 'moving'")
	}
	if r.ActivityType == "static" {
		if r.EventStart == nil {
			return errors.New("event_start is required for static activities")
		}
		if r.EventEnd == nil {
			return errors.New("event_end is required for static activities")
		}
		if !r.EventEnd.After(*r.EventStart) {
			return errors.New("event_end must be after event_start")
		}
	}
	return nil
}

func (r *RegisterSpotRequest) Validate() error {
	if err := validateName(r.Name); err != nil {
		return err
	}
	if err := validatePhone(r.Phone); err != nil {
		return err
	}
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	if err := validateText("title", r.Title, 200); err != nil {
		return err
	}
	if err := validateText("message", r.Message, 1000); err != nil {
		return err
	}
	return nil
}

type RegisterPersonRequest struct {
	Name           string `json:"name"`
	Phone          string `json:"phone"`
	Email          string `json:"email"`
	PhoneProtected bool   `json:"phone_protected"`
	HidePhone      bool   `json:"hide_phone"`
	HideEmail      bool   `json:"hide_email"`
}

func (r *RegisterPersonRequest) Validate() error {
	if err := validateName(r.Name); err != nil {
		return err
	}
	if err := validatePhone(r.Phone); err != nil {
		return err
	}
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	return nil
}

type UpdateSpotRequest struct {
	Name         string          `json:"name"`
	Phone        string          `json:"phone"`
	Email        string          `json:"email"`
	Title        string          `json:"title"`
	Message      string          `json:"message"`
	WorkingHours json.RawMessage `json:"working_hours,omitempty"`
	EventStart   *string         `json:"event_start,omitempty"`
	EventEnd     *string         `json:"event_end,omitempty"`
}

func (r *UpdateSpotRequest) Validate() error {
	if err := validateName(r.Name); err != nil {
		return err
	}
	if err := validatePhone(r.Phone); err != nil {
		return err
	}
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	if err := validateText("title", r.Title, 200); err != nil {
		return err
	}
	if err := validateText("message", r.Message, 1000); err != nil {
		return err
	}
	return nil
}

type UpdatePersonRequest struct {
	Name           string `json:"name"`
	Phone          string `json:"phone"`
	Email          string `json:"email"`
	HidePhone      bool   `json:"hide_phone"`
	HideEmail      bool   `json:"hide_email"`
	PhoneProtected bool   `json:"phone_protected"`
}

func (r *UpdatePersonRequest) Validate() error {
	if err := validateName(r.Name); err != nil {
		return err
	}
	if !r.PhoneProtected {
		if err := validatePhone(r.Phone); err != nil {
			return err
		}
	}
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	return nil
}

type UpdateStatusRequest struct {
	Active bool `json:"active"`
}

type UpdateLocationRequest struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

func (r *UpdateLocationRequest) Validate() error {
	return ValidateCoordinates(r.Lat, r.Lng)
}

type RaiseSignalRequest struct {
	PersonID        uuid.UUID `json:"person_id"`
	SpotID         uuid.UUID `json:"spot_id"`
	Lat             float64   `json:"lat"`
	Lng             float64   `json:"lng"`
	Message         string    `json:"message"`
	DurationMinutes int       `json:"duration_minutes"`
	ScheduleDate    *string   `json:"schedule_date,omitempty"`
	ScheduleEndDate *string   `json:"schedule_end_date,omitempty"`
	ScheduleStart   *string   `json:"schedule_start,omitempty"`
	ScheduleEnd     *string   `json:"schedule_end,omitempty"`
}

func (r *RaiseSignalRequest) IsScheduled() bool {
	return r.ScheduleDate != nil && r.ScheduleStart != nil && r.ScheduleEnd != nil
}

func (r *RaiseSignalRequest) Validate() error {
	if r.PersonID == uuid.Nil {
		return errors.New("person_id is required")
	}
	if r.SpotID == uuid.Nil {
		return errors.New("spot_id is required")
	}
	if r.Lat == 0 && r.Lng == 0 {
		return errors.New("lat and lng are required")
	}
	if err := ValidateCoordinates(r.Lat, r.Lng); err != nil {
		return err
	}
	if err := validateText("message", r.Message, 500); err != nil {
		return err
	}

	hasSchedule := r.ScheduleDate != nil || r.ScheduleStart != nil || r.ScheduleEnd != nil
	hasDuration := r.DurationMinutes > 0

	if hasSchedule && hasDuration {
		return errors.New("provide either duration or schedule, not both")
	}

	if hasSchedule {
		if r.ScheduleDate == nil || r.ScheduleStart == nil || r.ScheduleEnd == nil {
			return errors.New("schedule requires date, start, and end")
		}
		startDate, err := time.Parse("2006-01-02", *r.ScheduleDate)
		if err != nil {
			return errors.New("schedule_date must be YYYY-MM-DD")
		}
		// Default end date to start date if not provided
		endDate := startDate
		if r.ScheduleEndDate != nil {
			endDate, err = time.Parse("2006-01-02", *r.ScheduleEndDate)
			if err != nil {
				return errors.New("schedule_end_date must be YYYY-MM-DD")
			}
		} else {
			r.ScheduleEndDate = r.ScheduleDate
		}
		startTime, err := time.Parse("15:04", *r.ScheduleStart)
		if err != nil {
			return errors.New("schedule_start must be HH:MM")
		}
		endTime, err := time.Parse("15:04", *r.ScheduleEnd)
		if err != nil {
			return errors.New("schedule_end must be HH:MM")
		}
		startFull := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), startTime.Hour(), startTime.Minute(), 0, 0, time.UTC)
		endFull := time.Date(endDate.Year(), endDate.Month(), endDate.Day(), endTime.Hour(), endTime.Minute(), 0, 0, time.UTC)
		if !endFull.After(startFull) {
			return errors.New("schedule end must be after schedule start")
		}
	} else {
		if r.DurationMinutes < 15 || r.DurationMinutes > 1440 {
			return errors.New("duration must be between 15 and 1440 minutes")
		}
	}

	return nil
}

// --- Response types ---

type IDResponse struct {
	ID uuid.UUID `json:"id"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type PaginatedSpots struct {
	Spots   []SpotNearby `json:"spots"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

type SpotListItem struct {
	ID           uuid.UUID       `json:"id"`
	Name         string          `json:"name"`
	Phone        string          `json:"phone"`
	Email        string          `json:"email"`
	Title        string          `json:"title"`
	Message      string          `json:"message"`
	Active       bool            `json:"active"`
	Lat          *float64        `json:"lat,omitempty"`
	Lng          *float64        `json:"lng,omitempty"`
	PhotoURL     string          `json:"photo_url"`
	WorkingHours json.RawMessage `json:"working_hours,omitempty"`
	ActivityType string          `json:"activity_type"`
	EventStart   *time.Time      `json:"event_start,omitempty"`
	EventEnd     *time.Time      `json:"event_end,omitempty"`
	ArchivedAt   *time.Time      `json:"archived_at,omitempty"`
	UpdatedAt    *time.Time      `json:"updated_at,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
}

type PaginatedSpotList struct {
	Spots   []SpotListItem `json:"spots"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

type PersonListItem struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Phone          string    `json:"phone"`
	Email          string    `json:"email"`
	PhotoURL       string    `json:"photo_url"`
	Locked         bool      `json:"locked"`
	HidePhone      bool      `json:"hide_phone"`
	HideEmail      bool      `json:"hide_email"`
	PhoneProtected bool      `json:"phone_protected"`
	CreatedAt      time.Time `json:"created_at"`
}

type PaginatedPersonList struct {
	Persons  []PersonListItem `json:"persons"`
	Total    int              `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

type SignalPersonItem struct {
	ID              uuid.UUID `json:"id"`
	SpotID         uuid.UUID `json:"spot_id"`
	SpotTitle      string    `json:"spot_title"`
	SpotName       string    `json:"spot_name"`
	SpotPhotoURL   string    `json:"spot_photo_url"`
	ActivityType    string     `json:"activity_type"`
	Lat             float64    `json:"lat"`
	Lng             float64    `json:"lng"`
	Message         string     `json:"message"`
	ScheduleDate    *string    `json:"schedule_date,omitempty"`
	ScheduleEndDate *string    `json:"schedule_end_date,omitempty"`
	ScheduleStart   *string    `json:"schedule_start,omitempty"`
	ScheduleEnd     *string    `json:"schedule_end,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	ExpiresAt       time.Time  `json:"expires_at"`
	EventEnd        *time.Time `json:"event_end,omitempty"`
}

type SignalHistoryItem struct {
	ID              uuid.UUID `json:"id"`
	PersonID        uuid.UUID `json:"person_id"`
	PersonName      string    `json:"person_name"`
	SpotID         uuid.UUID `json:"spot_id"`
	SpotTitle      string    `json:"spot_title"`
	Lat             float64   `json:"lat"`
	Lng             float64   `json:"lng"`
	Message         string    `json:"message"`
	DurationMinutes int       `json:"duration_minutes"`
	ScheduleDate    *string   `json:"schedule_date,omitempty"`
	ScheduleEndDate *string   `json:"schedule_end_date,omitempty"`
	ScheduleStart   *string   `json:"schedule_start,omitempty"`
	ScheduleEnd     *string   `json:"schedule_end,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	ExpiresAt       time.Time `json:"expires_at"`
	Reason          string    `json:"reason"`
	MovedAt         time.Time `json:"moved_at"`
}

type PaginatedSignalHistory struct {
	Signals    []SignalHistoryItem `json:"signals"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

// --- Ratings ---

type RatingListItem struct {
	ID         uuid.UUID `json:"id"`
	PersonID   uuid.UUID `json:"person_id"`
	PersonName string    `json:"person_name"`
	SpotID    uuid.UUID `json:"spot_id"`
	SpotTitle string    `json:"spot_title"`
	SpotName  string    `json:"spot_name"`
	Score      int       `json:"score"`
	Comment    string    `json:"comment"`
	CreatedAt  time.Time `json:"created_at"`
}

type PaginatedRatings struct {
	Ratings []RatingListItem `json:"ratings"`
	Total   int              `json:"total"`
	Page    int              `json:"page"`
	PageSize int             `json:"page_size"`
}

type SpotRatingSummary struct {
	SpotID    uuid.UUID `json:"spot_id"`
	AvgScore   float64   `json:"avg_score"`
	TotalCount int       `json:"total_count"`
}

type CreateRatingRequest struct {
	PersonID uuid.UUID `json:"person_id"`
	SpotID  uuid.UUID `json:"spot_id"`
	Score    int       `json:"score"`
	Comment  string    `json:"comment"`
}

func (r *CreateRatingRequest) Validate() error {
	if r.PersonID == uuid.Nil {
		return errors.New("person_id is required")
	}
	if r.SpotID == uuid.Nil {
		return errors.New("spot_id is required")
	}
	if r.Score < 1 || r.Score > 5 {
		return errors.New("score must be between 1 and 5")
	}
	if err := validateText("comment", r.Comment, 1000); err != nil {
		return err
	}
	return nil
}

// --- Favorites ---

type AddFavoriteRequest struct {
	PersonID uuid.UUID `json:"person_id"`
	SpotID  uuid.UUID `json:"spot_id"`
}

func (r *AddFavoriteRequest) Validate() error {
	if r.PersonID == uuid.Nil {
		return errors.New("person_id is required")
	}
	if r.SpotID == uuid.Nil {
		return errors.New("spot_id is required")
	}
	return nil
}

type FavoriteItem struct {
	ID            uuid.UUID `json:"id"`
	PersonID      uuid.UUID `json:"person_id"`
	SpotID       uuid.UUID `json:"spot_id"`
	SpotTitle    string    `json:"spot_title"`
	SpotName     string    `json:"spot_name"`
	SpotPhone    string    `json:"spot_phone"`
	SpotActive   bool      `json:"spot_active"`
	SpotLat      *float64  `json:"spot_lat"`
	SpotLng      *float64  `json:"spot_lng"`
	SpotPhotoURL string    `json:"spot_photo_url"`
	SpotOwnerPhotoURL string `json:"spot_owner_photo_url"`
	CreatedAt     time.Time `json:"created_at"`
}

type PaginatedFavorites struct {
	Favorites []FavoriteItem `json:"favorites"`
	Total     int            `json:"total"`
	Page      int            `json:"page"`
	PageSize  int            `json:"page_size"`
}

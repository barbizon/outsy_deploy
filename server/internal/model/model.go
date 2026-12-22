package model

import (
        "crypto/sha256"
        "database/sql/driver"
        "encoding/hex"
        "encoding/json"
        "errors"
        "fmt"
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
        // HostNote: the host's note to everyone coming.
        HostNote     string          `json:"host_note"`
        ID           uuid.UUID       `json:"id"`
        OwnerID      *uuid.UUID      `json:"owner_id,omitempty"`
        IsPrivate    bool            `json:"is_private"`
        Name         string          `json:"name"`
        Phone        string          `json:"phone"`
        Email        string          `json:"email"`
        Title        string          `json:"title"`
        Message      string          `json:"message"`
        Categories []string `json:"categories"`
        Active       bool            `json:"active"`
        Lat          *float64        `json:"lat,omitempty"`
        Lng          *float64        `json:"lng,omitempty"`
        LocationName string          `json:"location_name"`
        PhotoURL     string          `json:"photo_url"`
        WorkingHours json.RawMessage `json:"working_hours,omitempty"`
        ActivityType string          `json:"activity_type"`
        EventStart   *time.Time      `json:"event_start,omitempty"`
        EventEnd     *time.Time      `json:"event_end,omitempty"`
        ArchivedAt   *time.Time      `json:"archived_at,omitempty"`
        UpdatedAt    time.Time       `json:"updated_at"`
        CreatedAt    time.Time       `json:"created_at"`
        CustomMarkerCaption string    `json:"custom_marker_caption,omitempty"`
        CustomMarkerURL     string    `json:"custom_marker_url,omitempty"`
        // Held: only the host sees the spot until the team reviews it.
        Held bool `json:"held"`
        // Unannounced: held since it was dropped, so nobody was told about it yet.
        Unannounced bool `json:"-"`
        }
type SpotNearby struct {
	// HostNote: the host's note to everyone coming.
	HostNote               string          `json:"host_note"`
	ID                     uuid.UUID       `json:"id"`
	OwnerID                *uuid.UUID      `json:"owner_id,omitempty"`
	IsPrivate              bool            `json:"is_private"`
	Name                   string          `json:"name"`
	OwnerName              string          `json:"owner_name"`
	Phone                  string          `json:"phone"`
	Email                  string          `json:"email"`
	Title                  string          `json:"title"`
	Message                string          `json:"message"`
	Categories []string `json:"categories"`
	Active                 bool            `json:"active"`
	Lat                    float64         `json:"lat"`
	Lng                    float64         `json:"lng"`
	LocationName           string          `json:"location_name"`
	Distance               float64         `json:"distance_km"`
	PhotoURL               string          `json:"photo_url"`
	OwnerPhotoURL          string          `json:"owner_photo_url"`
	WorkingHours           json.RawMessage `json:"working_hours,omitempty"`
	ActivityType           string          `json:"activity_type"`
	EventStart             *time.Time      `json:"event_start,omitempty"`
	EventEnd               *time.Time      `json:"event_end,omitempty"`
	CustomMarker           any             `json:"custom_marker,omitempty"`
}
type UserType struct {
        ID                    int               `json:"id"`
        Name                  string            `json:"name"`
        Description           string            `json:"description"`
        NameTranslated        map[string]string `json:"name_translated"`
        DescriptionTranslated map[string]string `json:"description_translated"`
        CreatedAt             time.Time         `json:"created_at"`
        ServiceIDs            []int             `json:"service_ids,omitempty"`
        Services              []BusinessService `json:"services,omitempty"`
}

type CreateUserTypeRequest struct {
        ID             int               `json:"id"`
        Name           string            `json:"name"`
        Description    string            `json:"description"`
        NameTranslated map[string]string `json:"name_translated"`
        ServiceIDs     []int             `json:"service_ids"`
}

func (r *CreateUserTypeRequest) Validate() error {
        if strings.TrimSpace(r.Name) == "" {
                return errors.New("name is required")
        }
        return nil
}

type UpdateUserTypeRequest struct {
        Name                  string            `json:"name"`
        Description           string            `json:"description"`
        NameTranslated        map[string]string `json:"name_translated"`
        DescriptionTranslated map[string]string `json:"description_translated"`
        ServiceIDs            []int             `json:"service_ids"`
}

func (r *UpdateUserTypeRequest) Validate() error {
        if strings.TrimSpace(r.Name) == "" {
                return errors.New("name is required")
        }
        return nil
}

type BusinessService struct {
        ID                    int               `json:"id"`
        Key                   string            `json:"key"`
        Name                  string            `json:"name"`
        Description           string            `json:"description"`
        NameTranslated        map[string]string `json:"name_translated"`
        DescriptionTranslated map[string]string `json:"description_translated"`
        ServiceConfig         any               `json:"config,omitempty"`
        CreatedAt             time.Time         `json:"created_at"`
}

type CreateBusinessServiceRequest struct {
        Key                   string            `json:"key"`
        Name                  string            `json:"name"`
        Description           string            `json:"description"`
        NameTranslated        map[string]string `json:"name_translated"`
        DescriptionTranslated map[string]string `json:"description_translated"`
        ServiceConfig         any               `json:"config"`
}

func (r *CreateBusinessServiceRequest) Validate() error {
        if strings.TrimSpace(r.Key) == "" {
                return errors.New("key is required")
        }
        if strings.TrimSpace(r.Name) == "" {
                return errors.New("name is required")
        }
        return nil
}

type UpdateBusinessServiceRequest struct {
        Key                   string            `json:"key"`
        Name                  string            `json:"name"`
        Description           string            `json:"description"`
        NameTranslated        map[string]string `json:"name_translated"`
        DescriptionTranslated map[string]string `json:"description_translated"`
        ServiceConfig         any               `json:"config"`
}

func (r *UpdateBusinessServiceRequest) Validate() error {
        if strings.TrimSpace(r.Key) == "" {
                return errors.New("key is required")
        }
        if strings.TrimSpace(r.Name) == "" {
                return errors.New("name is required")
        }
        return nil
}

// Date is a custom type for handling YYYY-MM-DDTHH:MM dates in JSON.
type Date time.Time

func (d *Date) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "null" || s == "" {
		return nil
	}
	// Try both datetime-local format and plain date format for backward compatibility
	t, err := time.Parse("2006-01-02T15:04", s)
	if err != nil {
		t, err = time.Parse("2006-01-02", s)
		if err != nil {
			return err
		}
	}
	*d = Date(t)
	return nil
}

func (d Date) MarshalJSON() ([]byte, error) {
	t := time.Time(d)
	if t.IsZero() {
		return []byte("null"), nil
	}
	return []byte("\"" + t.UTC().Format("2006-01-02T15:04") + "\""), nil
}

func (d Date) IsZero() bool {
	return time.Time(d).IsZero()
}

func (d Date) String() string {
	return time.Time(d).Format("2006-01-02T15:04")
}

func (d Date) Time() time.Time {
	return time.Time(d)
}

func (d Date) Before(u Date) bool {
	return time.Time(d).Before(time.Time(u))
}

func (d Date) After(u Date) bool {
	return time.Time(d).After(time.Time(u))
}

func (d *Date) Scan(value interface{}) error {
        if value == nil {
                *d = Date(time.Time{})
                return nil
        }
        t, ok := value.(time.Time)
        if !ok {
                return fmt.Errorf("failed to scan Date: %v", value)
        }
        *d = Date(t)
        return nil
}

func (d Date) Value() (driver.Value, error) {
        t := time.Time(d)
        if t.IsZero() {
                return nil, nil
        }
        return t, nil
}

type UserService struct {
	UserID     uuid.UUID `json:"user_id"`
	ServiceID  int       `json:"service_id"`
	ServiceKey string    `json:"service_key"`
	Config     any       `json:"config"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type UserServiceInstance struct {
        ID         uuid.UUID `json:"id"`
        UserID     uuid.UUID `json:"user_id"`
        ServiceKey string    `json:"service_key"`
        UserConfig any       `json:"user_config"`
        FromDate   Date      `json:"from_date"`
        ToDate     Date      `json:"to_date"`
        Active     bool      `json:"active"`
        // Country (ISO code) and City limit where a campaign is shown; empty: everywhere / the whole country.
        Country    string    `json:"country"`
        City       string    `json:"city"`
        CreatedAt  time.Time `json:"created_at"`
        UpdatedAt  time.Time `json:"updated_at"`
}

type CreateUserServiceInstanceRequest struct {
        ServiceKey string `json:"service_key"`
        UserConfig any    `json:"user_config"`
        FromDate   Date   `json:"from_date"`
        ToDate     Date   `json:"to_date"`
        Active     bool   `json:"active"`
        Country    string `json:"country"`
        City       string `json:"city"`
}

func (r *CreateUserServiceInstanceRequest) Validate() error {
        if strings.TrimSpace(r.ServiceKey) == "" {
                return errors.New("service_key is required")
        }
        if r.FromDate.IsZero() {
                return errors.New("from_date is required")
        }
        if r.ToDate.IsZero() {
                return errors.New("to_date is required")
        }
        return nil
}

type UpdateUserServiceInstanceRequest struct {
        UserConfig any    `json:"user_config"`
        FromDate   Date   `json:"from_date"`
        ToDate     Date   `json:"to_date"`
        Active     bool   `json:"active"`
        Country    string `json:"country"`
        City       string `json:"city"`
}

func (r *UpdateUserServiceInstanceRequest) Validate() error {
        if r.FromDate.IsZero() {
                return errors.New("from_date is required")
        }
        if r.ToDate.IsZero() {
                return errors.New("to_date is required")
        }
        return nil
}

type UpdateUserServiceRequest struct {
        Config any `json:"config"`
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
        Interests      []string  `json:"interests"`
        UserType       int       `json:"user_type"`
        CreatedAt      time.Time `json:"created_at"`
        // PendingPhotoURL is a new photo the team has not approved yet.
        PendingPhotoURL string `json:"pending_photo_url"`
        // Adult: confirmed 18+. TermsVersion: the last Terms version accepted, 0 for none.
        Adult        bool `json:"adult"`
        TermsVersion int  `json:"terms_version"`
}

type Signal struct {
        ID              uuid.UUID `json:"id"`
        PersonID        uuid.UUID `json:"person_id"`
        SpotID         uuid.UUID `json:"spot_id"`
        Lat             float64   `json:"lat"`
        Lng             float64   `json:"lng"`
        Message         string    `json:"message"`
        PulseType       int       `json:"pulse_type"`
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
        PulseType       int       `json:"pulse_type"`
        CreatedAt       time.Time `json:"created_at"`
        ExpiresAt       time.Time `json:"expires_at"`
}

// SignalAdminItem is a pulse in the admin list: the pulse and the spot it went to.
type SignalAdminItem struct {
        SignalListItem
        SpotID    uuid.UUID `json:"spot_id"`
        SpotTitle string    `json:"spot_title"`
        // Score is the person's rating of the spot, 0 when not rated.
        Score     int       `json:"score"`
}

type Circle struct {
        ID          uuid.UUID `json:"id"`
        OwnerID     uuid.UUID `json:"owner_id"`
        Name        string    `json:"name"`
        Description string    `json:"description"`
        // JoinCode: the host shares it; whoever types it joins the circle.
        JoinCode  string    `json:"join_code"`
        CreatedAt time.Time `json:"created_at"`
}

// NoteRequest carries a short text: the host's note on a spot, or a joiner's message on their pulse.
type NoteRequest struct {
        Text string `json:"text"`
}

// Validate keeps the text short.
func (r *NoteRequest) Validate() error {
        if len([]rune(r.Text)) > 200 {
                return fmt.Errorf("text must be at most 200 characters")
        }
        return nil
}

// JoinCircleRequest: the code a host shared.
type JoinCircleRequest struct {
        Code string `json:"code"`
}

// JoinedCircle tells the person which circle they joined.
type JoinedCircle struct {
        CircleName string `json:"circle_name"`
        OwnerName  string `json:"owner_name"`
}

type CircleMember struct {
        CircleID  uuid.UUID `json:"circle_id"`
        PersonID  uuid.UUID `json:"person_id"`
        CreatedAt time.Time `json:"created_at"`
}

type CircleMemberListItem struct {
        PersonID  uuid.UUID `json:"person_id"`
        Name      string    `json:"person_name"`
        PhotoURL  string    `json:"person_photo_url"`
        CreatedAt time.Time `json:"created_at"`
}

// --- Request types ---

type RegisterSpotRequest struct {
        Name         string          `json:"name"`
        Phone        string          `json:"phone"`
        Email        string          `json:"email"`
        Title        string          `json:"title"`
        Message      string          `json:"message"`
        Categories []string `json:"categories"`
        WorkingHours json.RawMessage `json:"working_hours,omitempty"`
        OwnerID      uuid.UUID       `json:"owner_id,omitempty"`
        IsPrivate    bool            `json:"is_private"`
        CircleIDs    []uuid.UUID     `json:"circle_ids,omitempty"`
        ActivityType string          `json:"activity_type"`
        EventStart   *time.Time      `json:"event_start,omitempty"`
        EventEnd     *time.Time      `json:"event_end,omitempty"`
        LocationName string          `json:"location_name"`
        // Held keeps a new spot for the host only until the team reviews it.
        Held bool `json:"-"`
}

type BulkDeleteSpotsRequest struct {
        IDs []uuid.UUID `json:"ids"`
}

type CreateActivityRequest struct {
        Title        string          `json:"title"`
        Message      string          `json:"message"`
        Categories []string `json:"categories"`
        WorkingHours json.RawMessage `json:"working_hours,omitempty"`
        IsPrivate    bool            `json:"is_private"`
        CircleIDs    []uuid.UUID     `json:"circle_ids,omitempty"`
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
        Name           string   `json:"name"`
        Phone          string   `json:"phone"`
        Email          string   `json:"email"`
        PhoneProtected bool     `json:"phone_protected"`
        HidePhone      bool     `json:"hide_phone"`
        HideEmail      bool     `json:"hide_email"`
        Interests      []string `json:"interests"`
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
        Categories []string `json:"categories"`
        WorkingHours json.RawMessage `json:"working_hours,omitempty"`
        IsPrivate    bool            `json:"is_private"`
        CircleIDs    []uuid.UUID     `json:"circle_ids,omitempty"`
        EventStart   *string         `json:"event_start,omitempty"`
        EventEnd     *string         `json:"event_end,omitempty"`
        LocationName string          `json:"location_name"`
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
        Name           string   `json:"name"`
        Phone          string   `json:"phone"`
        Email          string   `json:"email"`
        HidePhone      bool     `json:"hide_phone"`
        HideEmail      bool     `json:"hide_email"`
        PhoneProtected bool     `json:"phone_protected"`
        Interests      []string `json:"interests"`
        UserType       *int     `json:"user_type,omitempty"`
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
        Lat          float64 `json:"lat"`
        Lng          float64 `json:"lng"`
        LocationName string  `json:"location_name"`
}

func (r *UpdateLocationRequest) Validate() error {
        return ValidateCoordinates(r.Lat, r.Lng)
}

type RaiseSignalRequest struct {
        PersonID        uuid.UUID  `json:"person_id"`
        SpotID          uuid.UUID  `json:"spot_id"`
        Lat             float64    `json:"lat"`
        Lng             float64    `json:"lng"`
        LocationName    string     `json:"location_name"`
        Message         string     `json:"message"`
        PulseType       int        `json:"pulse_type,omitempty"`
        ExpiresAt       *time.Time `json:"-"` // set by handler from spot.EventEnd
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

        if r.PulseType == 0 {
                r.PulseType = 1 // default to Interested
        }
        if r.PulseType < 1 || r.PulseType > 3 {
                return errors.New("invalid pulse_type (1=Interested, 2=Committed, 3=Arrived)")
        }

        return nil
}

type CreateCircleRequest struct {
        Name        string `json:"name"`
        Description string `json:"description"`
}

func (r *CreateCircleRequest) Validate() error {
        if strings.TrimSpace(r.Name) == "" {
                return errors.New("name is required")
        }
        if len(r.Name) > 100 {
                return errors.New("name must be 100 characters or less")
        }
        return nil
}

type UpdateCircleRequest struct {
        Name        string `json:"name"`
        Description string `json:"description"`
}

func (r *UpdateCircleRequest) Validate() error {
        if strings.TrimSpace(r.Name) == "" {
                return errors.New("name is required")
        }
        if len(r.Name) > 100 {
                return errors.New("name must be 100 characters or less")
        }
        return nil
}

type AddCircleMemberRequest struct {
        PersonID uuid.UUID `json:"person_id"`
}

// --- Response types ---

type IDResponse struct {
        ID uuid.UUID `json:"id"`
}

type IntIDResponse struct {
        ID int `json:"id"`
}

type ErrorResponse struct {
        Error string `json:"error"`
}

// APIError is the error object inside APIResponse.
type APIError struct {
        Message string `json:"message"`
}

// APIResponse is the unified envelope for all API responses.
type APIResponse struct {
        Status    string      `json:"status"`              // "ok" or "error"
        OutsyCode string      `json:"outsy_code"`          // reserved, always "" for now
        Data      interface{} `json:"data"`                // payload or null
        Error     *APIError   `json:"error"`               // null on success
        Total     *int        `json:"total,omitempty"`     // pagination only
        Page      *int        `json:"page,omitempty"`      // pagination only
        PageSize  *int        `json:"page_size,omitempty"` // pagination only
}

type PaginatedSpots struct {
        Spots   []SpotNearby `json:"spots"`
        Total    int           `json:"total"`
        Page     int           `json:"page"`
        PageSize int           `json:"page_size"`
}

type SpotListItem struct {
        ID           uuid.UUID       `json:"id"`
        OwnerID      *uuid.UUID      `json:"owner_id,omitempty"`
        IsPrivate    bool            `json:"is_private"`
        Name         string          `json:"name"`
        Phone        string          `json:"phone"`
        Email        string          `json:"email"`
        Title        string          `json:"title"`
        Message      string          `json:"message"`
        Categories []string `json:"categories"`
        Active       bool            `json:"active"`
        Lat          *float64        `json:"lat,omitempty"`
        Lng          *float64        `json:"lng,omitempty"`
        LocationName string          `json:"location_name"`
        PhotoURL     string          `json:"photo_url"`
        WorkingHours json.RawMessage `json:"working_hours,omitempty"`
        ActivityType string          `json:"activity_type"`
        EventStart   *time.Time      `json:"event_start,omitempty"`
        EventEnd     *time.Time      `json:"event_end,omitempty"`
        ArchivedAt   *time.Time      `json:"archived_at,omitempty"`
        UpdatedAt    *time.Time      `json:"updated_at,omitempty"`
        CreatedAt    time.Time       `json:"created_at"`
        AvgScore     float64         `json:"avg_score"`
        RatingCount  int             `json:"rating_count"`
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
        Interests      []string  `json:"interests"`
        UserType       int       `json:"user_type"`
        CreatedAt      time.Time `json:"created_at"`
}

type PaginatedPersonList struct {
        Persons  []PersonListItem `json:"persons"`
        Total    int              `json:"total"`
        Page     int              `json:"page"`
        PageSize int              `json:"page_size"`
}

type SignalPersonItem struct {
        ID              uuid.UUID  `json:"id"`
        SpotID         uuid.UUID  `json:"spot_id"`
        SpotTitle      string     `json:"spot_title"`
        SpotName       string     `json:"spot_name"`
        SpotPhotoURL   string     `json:"spot_photo_url"`
        ActivityType    string      `json:"activity_type"`
        Lat             float64     `json:"lat"`
        Lng             float64     `json:"lng"`
        Message         string      `json:"message"`
        PulseType       int        `json:"pulse_type"`
        CreatedAt       time.Time   `json:"created_at"`
        ExpiresAt       time.Time   `json:"expires_at"`
        EventStart      *time.Time  `json:"event_start,omitempty"`
        EventEnd        *time.Time  `json:"event_end,omitempty"`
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
        PulseType       int       `json:"pulse_type"`
        CreatedAt       time.Time `json:"created_at"`
        ExpiresAt       time.Time `json:"expires_at"`
        Reason          string    `json:"reason"`
        MovedAt         time.Time `json:"moved_at"`
        // MyScore is the person's own rating of the spot, 0 when not rated (their own list only).
        MyScore         int       `json:"my_score"`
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

// --- Feedback ---

type Feedback struct {
        ID        uuid.UUID `json:"id"`
        UserID    uuid.UUID `json:"user_id"`
        Subject   string    `json:"subject"`
        Message   string    `json:"message"`
        CreatedAt time.Time `json:"created_at"`
}

type FeedbackListItem struct {
        ID         uuid.UUID `json:"id"`
        UserID     uuid.UUID `json:"user_id"`
        UserName   string    `json:"user_name"`
        UserEmail  string    `json:"user_email"`
        UserPhone  string    `json:"user_phone"`
        Subject    string    `json:"subject"`
        Message    string    `json:"message"`
        CreatedAt  time.Time `json:"created_at"`
}

type PaginatedFeedback struct {
        Feedbacks []FeedbackListItem `json:"feedbacks"`
        Total     int                `json:"total"`
        Page      int                `json:"page"`
        PageSize  int                `json:"page_size"`
}

type CreateFeedbackRequest struct {
        Subject string `json:"subject"`
        Message string `json:"message"`
}

func (r *CreateFeedbackRequest) Validate() error {
        if strings.TrimSpace(r.Subject) == "" {
                return errors.New("subject is required")
        }
        if strings.TrimSpace(r.Message) == "" {
                return errors.New("message is required")
        }
        if err := validateText("message", r.Message, 300); err != nil {
                return err
        }
        return nil
}

// OKResponse builds a success APIResponse with optional data.
func OKResponse(data interface{}) APIResponse {
        return APIResponse{Status: "ok", OutsyCode: "", Data: data, Error: nil}
}

// OKPagedResponse builds a success APIResponse for paginated data.
func OKPagedResponse(data interface{}, total, page, pageSize int) APIResponse {
        return APIResponse{
                Status:    "ok",
                OutsyCode: "",
                Data:      data,
                Error:     nil,
                Total:     &total,
                Page:      &page,
                PageSize:  &pageSize,
        }
}

// ErrResponse builds an error APIResponse.
func ErrResponse(message string) APIResponse {
        return APIResponse{Status: "error", OutsyCode: "", Data: nil, Error: &APIError{Message: message}}
}

// SignalCounts is the anonymous pulse summary of a spot, shown to anyone who is not its owner.
type SignalCounts struct {
	Interested int `json:"interested"`
	Committed  int `json:"committed"`
	Here       int `json:"here"`
}

// ReportMapMissingRequest is a point the app showed with OpenStreetMap because our map doesn't cover it.
type ReportMapMissingRequest struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
	// ISO country code ("IT") from the phone's geocoder; empty when unknown.
	Country string `json:"country"`
}

// MapMissingArea is a city outside our map files and how often people looked around it.
type MapMissingArea struct {
	ID        uuid.UUID `json:"id"`
	Country   string    `json:"country"`
	// The country's nearest city of 100,000+; empty when the country is unknown or has none.
	City      string    `json:"city"`
	Hits      int       `json:"hits"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
}

// MapSource is one map file we host (a country or region), drawn by the app where it covers the view.
type MapSource struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	URL     string    `json:"url"`
	Version int       `json:"version"`
	Active  bool      `json:"active"`
	// Country is the ISO code of a map the server built ("" for maps added by URL).
	Country string `json:"country"`
	// City names a city map ("London"); "" for a whole country or a map added by URL.
	City string `json:"city"`
	// Lat and Lng are a city map's centre (console only, from the embedded city list).
	Lat float64 `json:"lat,omitempty"`
	Lng float64 `json:"lng,omitempty"`
	// Status: MapStatusQueued, MapStatusBuilding, MapStatusReady or MapStatusFailed.
	Status    string `json:"status"`
	File      string `json:"-"`
	SizeBytes int64  `json:"size_bytes"`
	// Error says why a build failed.
	Error string `json:"error"`
	// Area is the simplified country or city outline the app tests the view against (metadata only).
	Area      json.RawMessage `json:"area,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

// Hosted map statuses. Only ready maps can be turned on.
const (
	// MapStatusQueued waits for the build before it to finish.
	MapStatusQueued   = "queued"
	MapStatusBuilding = "building"
	MapStatusReady    = "ready"
	MapStatusFailed   = "failed"
)

// Default and allowed side of a city map's square, in km.
const (
	MapCitySizeDefault = 50
	MapCitySizeMin     = 10
	MapCitySizeMax     = 200
)

// MapEstimateRequest names one map to size: a country, or a city in it when City is set.
type MapEstimateRequest struct {
	Country string `json:"country"`
	City    string `json:"city"`
	// SizeKm is the side of a city map's square; 0 means MapCitySizeDefault.
	SizeKm int `json:"size_km"`
}

// MapBuildRequest asks to build a country's map, or one map per listed city.
type MapBuildRequest struct {
	Country string   `json:"country"`
	Cities  []string `json:"cities"`
	SizeKm  int      `json:"size_km"`
}

// NewMapBuild is a map about to be built.
type NewMapBuild struct {
	Name    string
	Country string
	City    string
	URL     string
	File    string
	// Status is MapStatusBuilding for the first of a batch, MapStatusQueued for the rest.
	Status string
}

// SaveMapSourceRequest creates or updates a hosted map file (admin console).
type SaveMapSourceRequest struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Version int    `json:"version"`
	Active  bool   `json:"active"`
}

// Validate trims the fields and checks a hosted map has a name, an http(s) URL and a version from 1.
func (r *SaveMapSourceRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.URL = strings.TrimSpace(r.URL)
	if r.Name == "" {
		return fmt.Errorf("name is required")
	}
	if !strings.HasPrefix(r.URL, "https://") && !strings.HasPrefix(r.URL, "http://") {
		return fmt.Errorf("url must start with https:// or http://")
	}
	if r.Version < 1 {
		return fmt.Errorf("version must be 1 or more")
	}
	return nil
}

// MyPlace is one of a person's own places; only they see it.
type MyPlace struct {
	ID uuid.UUID `json:"id"`
	// Kind is "home", "work" or "star": one home, one work, any number of favourites ("star").
	Kind string  `json:"kind"`
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
	// Name is the address the phone found for the point.
	Name string `json:"name"`
	// Label is the name the person gave a favourite ("Gym").
	Label string `json:"label"`
}

var MyPlaceKinds = []string{"home", "work", "star"}

// PersonNearPlace is someone to tell about a new spot, with the kind of their place it is near.
type PersonNearPlace struct {
	PersonID uuid.UUID
	Kind     string
	Label    string
	// Meters from that place to the spot.
	Meters float64
}

// Package push sends notifications to phones through Firebase Cloud Messaging.
package push

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/google/uuid"
	"golang.org/x/oauth2/google"
)

// Message is one notification. Data travels with it to the app; "spot_id" opens that spot on tap.
type Message struct {
	Title string
	Body  string
	Data  map[string]string
}

// ErrTokenGone means Firebase no longer knows the phone (app removed, token replaced).
var ErrTokenGone = errors.New("push token is no longer registered")

// Sender talks to Firebase with the project's service account key.
type Sender struct {
	url    string
	client *http.Client
}

// NewSender reads the service account key (the JSON file's content).
func NewSender(credentialsJSON string) (*Sender, error) {
	var key struct {
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal([]byte(credentialsJSON), &key); err != nil || key.ProjectID == "" {
		return nil, errors.New("FIREBASE_CREDENTIALS is not a service account key")
	}
	cfg, err := google.JWTConfigFromJSON([]byte(credentialsJSON), "https://www.googleapis.com/auth/firebase.messaging")
	if err != nil {
		return nil, fmt.Errorf("read FIREBASE_CREDENTIALS: %w", err)
	}
	return &Sender{
		url:    "https://fcm.googleapis.com/v1/projects/" + key.ProjectID + "/messages:send",
		client: cfg.Client(context.Background()),
	}, nil
}

// Send delivers one message to one phone.
func (s *Sender) Send(ctx context.Context, phone Phone, m Message) error {
	// A notification message, so it shows with the app open or closed, plus Data as JSON in "body":
	// that is where expo-notifications reads it, also after a tap.
	extra := []byte("{}")
	if m.Data != nil {
		extra, _ = json.Marshal(m.Data)
	}
	body, _ := json.Marshal(map[string]any{"message": map[string]any{
		"token":        phone.Token,
		"notification": map[string]string{"title": m.Title, "body": m.Body},
		"data":         map[string]string{"body": string(extra)},
		"android": map[string]any{
			"priority":     "HIGH",
			"notification": map[string]string{"channel_id": phone.Channel},
		},
	}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("send push: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return ErrTokenGone
	}
	if res.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 500))
		return fmt.Errorf("send push: firebase answered %d: %s", res.StatusCode, detail)
	}
	return nil
}

// Notification kinds a person can turn off in Settings. KindReminder is set by the phone itself;
// the server only keeps its switch.
const (
	KindPulse      = "pulse"
	KindSpotChange = "spot_change"
	KindCircleSpot = "circle_spot"
	KindReminder   = "reminder"
	KindNearPlace  = "near_place"
)

// Kinds lists every kind, in the order Settings shows them.
var Kinds = []string{KindPulse, KindSpotChange, KindCircleSpot, KindNearPlace, KindReminder}

// Channels are the Android channels the app makes, one per sound: the phone's own, OUTSY's, none.
// The first is for apps that never told us.
var Channels = []string{"default", "outsy", "silent"}

// Phone is one registered phone, the language its app runs in and its time zone ("Asia/Jerusalem";
// empty for an app that never told us).
type Phone struct {
	Token string
	Lang  string
	TZ    string
	// Channel decides the sound; one of Channels.
	Channel string
}

// TokenStore is where a person's phones are kept.
type TokenStore interface {
	// PhonesFor returns the person's phones, or none when the person turned this kind off.
	PhonesFor(ctx context.Context, personID uuid.UUID, kind string) ([]Phone, error)
	Delete(ctx context.Context, token string) error
}

// Notifier is the one way to notify a person; every notification kind goes through Notify.
type Notifier struct {
	Sender *Sender
	Tokens TokenStore
}

// Enabled is false when the server has no Firebase key (push is off).
func (n *Notifier) Enabled() bool { return n.Sender != nil }

// Notify sends a message of this kind to every phone of the person, built for each phone, and
// forgets phones Firebase no longer knows. It returns how many phones got it.
func (n *Notifier) Notify(ctx context.Context, personID uuid.UUID, kind string, build func(phone Phone) Message) (int, error) {
	if !n.Enabled() {
		return 0, nil
	}
	phones, err := n.Tokens.PhonesFor(ctx, personID, kind)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, phone := range phones {
		err := n.Sender.Send(ctx, phone, build(phone))
		switch {
		case err == nil:
			sent++
		case errors.Is(err, ErrTokenGone):
			if err := n.Tokens.Delete(ctx, phone.Token); err != nil {
				log.Printf("push: forget token: %v", err)
			}
		default:
			log.Printf("push: %v", err)
		}
	}
	return sent, nil
}

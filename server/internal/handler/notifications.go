package handler

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/push"
)

// NotifyAudience finds who an event concerns.
type NotifyAudience interface {
	PeopleGoing(ctx context.Context, spotID uuid.UUID) ([]uuid.UUID, error)
	CircleMembers(ctx context.Context, circleIDs []uuid.UUID) ([]uuid.UUID, error)
}

// pulseQuiet is how long a host hears nothing more about a spot after one notification.
const pulseQuiet = 10 * time.Minute

// Notifications turns what happens in the app into push notifications. Each method returns at once;
// sending runs in the background and never fails the request. A nil *Notifications does nothing.
type Notifications struct {
	notifier PushNotifier
	audience NotifyAudience
	signals  interface {
		CountBySpot(ctx context.Context, spotID uuid.UUID) (model.SignalCounts, error)
	}

	mu        sync.Mutex
	lastPulse map[uuid.UUID]time.Time
}

func NewNotifications(notifier PushNotifier, audience NotifyAudience, signals interface {
	CountBySpot(ctx context.Context, spotID uuid.UUID) (model.SignalCounts, error)
}) *Notifications {
	return &Notifications{notifier: notifier, audience: audience, signals: signals, lastPulse: map[uuid.UUID]time.Time{}}
}

// Notification texts per app language; English when a language is missing.
var pushTexts = map[string]map[string]string{
	"en": {"pulse": "%d going · %d interested", "moved": "New place: %s", "time": "The time has changed", "cancelled": "This spot was cancelled", "invite": "%s invites you"},
	"he": {"pulse": "%d מגיעים · %d מתעניינים", "moved": "מקום חדש: %s", "time": "השעה השתנתה", "cancelled": "הספוט בוטל", "invite": "%s מזמין/ה אותך"},
	"ru": {"pulse": "Идут: %d · Интересуются: %d", "moved": "Новое место: %s", "time": "Время изменилось", "cancelled": "Спот отменён", "invite": "%s приглашает вас"},
	"ar": {"pulse": "%d قادمون · %d مهتمون", "moved": "مكان جديد: %s", "time": "تم تغيير الوقت", "cancelled": "تم إلغاء هذا النشاط", "invite": "%s يدعوك"},
	"es": {"pulse": "%d van · %d interesados", "moved": "Nuevo lugar: %s", "time": "La hora ha cambiado", "cancelled": "Este spot se canceló", "invite": "%s te invita"},
	"fr": {"pulse": "%d viennent · %d intéressés", "moved": "Nouveau lieu : %s", "time": "L'heure a changé", "cancelled": "Ce spot a été annulé", "invite": "%s vous invite"},
	"it": {"pulse": "%d vengono · %d interessati", "moved": "Nuovo posto: %s", "time": "L'orario è cambiato", "cancelled": "Questo spot è stato annullato", "invite": "%s ti invita"},
}

func pushText(lang, key string, args ...any) string {
	texts, ok := pushTexts[lang]
	if !ok {
		texts = pushTexts["en"]
	}
	return fmt.Sprintf(texts[key], args...)
}

func spotData(spotID uuid.UUID) map[string]string {
	return map[string]string{"spot_id": spotID.String()}
}

func (n *Notifications) run(what string, job func(ctx context.Context) error) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := job(ctx); err != nil {
			log.Printf("notify %s: %v", what, err)
		}
	}()
}

func (n *Notifications) toAll(ctx context.Context, people []uuid.UUID, except *uuid.UUID, kind string, build func(lang string) push.Message) {
	for _, id := range people {
		if except != nil && id == *except {
			continue
		}
		if _, err := n.notifier.Notify(ctx, id, kind, build); err != nil {
			log.Printf("notify %s: %v", kind, err)
		}
	}
}

// PulseRaised tells the host how many people are coming: at most once per spot every 10 minutes.
func (n *Notifications) PulseRaised(spot *model.Spot) {
	if n == nil || spot.OwnerID == nil {
		return
	}
	n.mu.Lock()
	quiet := time.Since(n.lastPulse[spot.ID]) < pulseQuiet
	if !quiet {
		n.lastPulse[spot.ID] = time.Now()
	}
	n.mu.Unlock()
	if quiet {
		return
	}
	n.run("pulse", func(ctx context.Context) error {
		counts, err := n.signals.CountBySpot(ctx, spot.ID)
		if err != nil {
			return err
		}
		_, err = n.notifier.Notify(ctx, *spot.OwnerID, push.KindPulse, func(lang string) push.Message {
			return push.Message{Title: spot.Title, Body: pushText(lang, "pulse", counts.Committed+counts.Here, counts.Interested), Data: spotData(spot.ID)}
		})
		return err
	})
}

// spotChanged tells everyone with a live pulse on the spot. The people are read before the job starts,
// because a cancelled spot loses its pulses.
func (n *Notifications) spotChanged(spot *model.Spot, key string, args ...any) {
	if n == nil {
		return
	}
	people, err := n.audience.PeopleGoing(context.Background(), spot.ID)
	if err != nil {
		log.Printf("notify %s: %v", key, err)
		return
	}
	n.run(key, func(ctx context.Context) error {
		n.toAll(ctx, people, spot.OwnerID, push.KindSpotChange, func(lang string) push.Message {
			return push.Message{Title: spot.Title, Body: pushText(lang, key, args...), Data: spotData(spot.ID)}
		})
		return nil
	})
}

// SpotMoved: the host changed the place.
func (n *Notifications) SpotMoved(spot *model.Spot, place string) { n.spotChanged(spot, "moved", place) }

// SpotTimeChanged: the host changed when it starts.
func (n *Notifications) SpotTimeChanged(spot *model.Spot) { n.spotChanged(spot, "time") }

// SpotCancelled: the host removed the spot. Call it before the spot is removed.
func (n *Notifications) SpotCancelled(spot *model.Spot) { n.spotChanged(spot, "cancelled") }

// SpotDropped invites the members of the circles the spot was dropped for.
func (n *Notifications) SpotDropped(spotID, ownerID uuid.UUID, ownerName, title string, circleIDs []uuid.UUID) {
	if n == nil || len(circleIDs) == 0 {
		return
	}
	n.run("invite", func(ctx context.Context) error {
		people, err := n.audience.CircleMembers(ctx, circleIDs)
		if err != nil {
			return err
		}
		n.toAll(ctx, people, &ownerID, push.KindCircleSpot, func(lang string) push.Message {
			return push.Message{Title: pushText(lang, "invite", ownerName), Body: title, Data: spotData(spotID)}
		})
		return nil
	})
}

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

// NearbyPeople finds who has a place near a point and an interest among the categories.
type NearbyPeople interface {
	PeopleNear(ctx context.Context, lat, lng float64, categories []string) ([]model.PersonNearPlace, error)
}

// Notifications turns what happens in the app into push notifications. Each method returns at once;
// sending runs in the background and never fails the request. A nil *Notifications does nothing.
type Notifications struct {
	notifier PushNotifier
	audience NotifyAudience
	signals  interface {
		CountBySpot(ctx context.Context, spotID uuid.UUID) (model.SignalCounts, error)
	}

	nearby NearbyPeople

	mu        sync.Mutex
	limits    model.NotificationLimits
	lastPulse map[uuid.UUID]time.Time
	// lastInvite is when a host last invited a person: [host, person].
	lastInvite map[[2]uuid.UUID]time.Time
	sentDay    string
	nearSent   map[uuid.UUID]int
	newSent    map[uuid.UUID]int
}

func NewNotifications(notifier PushNotifier, audience NotifyAudience, signals interface {
	CountBySpot(ctx context.Context, spotID uuid.UUID) (model.SignalCounts, error)
}, nearby NearbyPeople) *Notifications {
	return &Notifications{notifier: notifier, audience: audience, signals: signals, nearby: nearby, lastPulse: map[uuid.UUID]time.Time{}, lastInvite: map[[2]uuid.UUID]time.Time{}, limits: model.DefaultNotificationLimits}
}

// SetLimits changes how often people are notified, from now on.
func (n *Notifications) SetLimits(limits model.NotificationLimits) {
	n.mu.Lock()
	n.limits = limits
	n.mu.Unlock()
}

// Notification texts per app language; English when a language is missing.
var pushTexts = map[string]map[string]string{
	"en": {"pulse": "%d going · %d interested", "moved": "New place: %s", "time": "The time has changed", "cancelled": "This spot was cancelled", "invite": "%s invites you", "near_home": "New near home", "near_work": "New near work", "near_star": "New near your place", "near_named": "New near %s"},
	"he": {"pulse": "%d מגיעים · %d מתעניינים", "moved": "מקום חדש: %s", "time": "השעה השתנתה", "cancelled": "הספוט בוטל", "invite": "%s מזמין/ה אותך", "near_home": "חדש ליד הבית", "near_work": "חדש ליד העבודה", "near_star": "חדש ליד המקום שלך", "near_named": "חדש ליד %s"},
	"ru": {"pulse": "Идут: %d · Интересуются: %d", "moved": "Новое место: %s", "time": "Время изменилось", "cancelled": "Спот отменён", "invite": "%s приглашает вас", "near_home": "Новое рядом с домом", "near_work": "Новое рядом с работой", "near_star": "Новое рядом с вашим местом", "near_named": "Новое рядом: %s"},
	"ar": {"pulse": "%d قادمون · %d مهتمون", "moved": "مكان جديد: %s", "time": "تم تغيير الوقت", "cancelled": "تم إلغاء هذا النشاط", "invite": "%s يدعوك", "near_home": "جديد قرب البيت", "near_work": "جديد قرب العمل", "near_star": "جديد قرب مكانك", "near_named": "جديد قرب %s"},
	"es": {"pulse": "%d van · %d interesados", "moved": "Nuevo lugar: %s", "time": "La hora ha cambiado", "cancelled": "Este spot se canceló", "invite": "%s te invita", "near_home": "Nuevo cerca de casa", "near_work": "Nuevo cerca del trabajo", "near_star": "Nuevo cerca de tu lugar", "near_named": "Nuevo cerca de %s"},
	"fr": {"pulse": "%d viennent · %d intéressés", "moved": "Nouveau lieu : %s", "time": "L'heure a changé", "cancelled": "Ce spot a été annulé", "invite": "%s vous invite", "near_home": "Nouveau près de chez vous", "near_work": "Nouveau près du travail", "near_star": "Nouveau près de votre lieu", "near_named": "Nouveau près de %s"},
	"it": {"pulse": "%d vengono · %d interessati", "moved": "Nuovo posto: %s", "time": "L'orario è cambiato", "cancelled": "Questo spot è stato annullato", "invite": "%s ti invita", "near_home": "Novità vicino a casa", "near_work": "Novità vicino al lavoro", "near_star": "Novità vicino al tuo posto", "near_named": "Novità vicino a %s"},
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
	quiet := time.Since(n.lastPulse[spot.ID]) < time.Duration(n.limits.PulseQuietMinutes)*time.Minute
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
func (n *Notifications) SpotMoved(spot *model.Spot, place string) {
	n.spotChanged(spot, "moved", place)
}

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
		var invited []uuid.UUID
		for _, id := range people {
			if id != ownerID && n.inviteAllowed(ownerID, id) {
				invited = append(invited, id)
			}
		}
		n.toAll(ctx, invited, nil, push.KindCircleSpot, func(lang string) push.Message {
			return push.Message{Title: pushText(lang, "invite", ownerName), Body: title, Data: spotData(spotID)}
		})
		return nil
	})
}

// SpotPlaced tells people with a place near a new public spot that matches their interests;
// people who chose no interests hear about every such spot.
// Call it when a spot gets its first location; lat and lng are that location.
func (n *Notifications) SpotPlaced(spot *model.Spot, lat, lng float64) {
	if n == nil || spot.IsPrivate {
		return
	}
	n.run("near place", func(ctx context.Context) error {
		people, err := n.nearby.PeopleNear(ctx, lat, lng, spot.Categories)
		if err != nil {
			return err
		}
		for _, p := range people {
			if (spot.OwnerID != nil && p.PersonID == *spot.OwnerID) || !n.nearAllowed(p.PersonID) {
				continue
			}
			title := func(lang string) string { return pushText(lang, "near_"+p.Kind) }
			if p.Label != "" {
				title = func(lang string) string { return pushText(lang, "near_named", p.Label) }
			}
			if _, err := n.notifier.Notify(ctx, p.PersonID, push.KindNearPlace, func(lang string) push.Message {
				return push.Message{Title: title(lang), Body: spot.Title, Data: spotData(spot.ID)}
			}); err != nil {
				log.Printf("notify %s: %v", push.KindNearPlace, err)
			}
		}
		return nil
	})
}

// inviteAllowed counts one more circle invite from the host to the person: one per host every
// limits.InviteQuietMinutes, within the person's daily limit of new-spot notifications.
func (n *Notifications) inviteAllowed(host, person uuid.UUID) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	key := [2]uuid.UUID{host, person}
	if time.Since(n.lastInvite[key]) < time.Duration(n.limits.InviteQuietMinutes)*time.Minute || !n.countNewSpot(person) {
		return false
	}
	n.lastInvite[key] = time.Now()
	return true
}

// nearAllowed counts one more "near your place" notification for the person, up to the daily limits.
func (n *Notifications) nearAllowed(personID uuid.UUID) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.newDay()
	if n.nearSent[personID] >= n.limits.NearPlaceDaily || !n.countNewSpot(personID) {
		return false
	}
	n.nearSent[personID]++
	return true
}

// newDay empties the daily counts when the date changes. Call it with mu held.
func (n *Notifications) newDay() {
	if today := time.Now().Format(time.DateOnly); today != n.sentDay {
		n.sentDay, n.nearSent, n.newSent = today, map[uuid.UUID]int{}, map[uuid.UUID]int{}
	}
}

// countNewSpot counts one more new-spot notification for the person, up to limits.NewSpotDaily.
// Call it with mu held.
func (n *Notifications) countNewSpot(personID uuid.UUID) bool {
	n.newDay()
	if n.newSent[personID] >= n.limits.NewSpotDaily {
		return false
	}
	n.newSent[personID]++
	return true
}

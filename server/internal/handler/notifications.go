package handler

import (
	"context"
	"fmt"
	"log"
	"slices"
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
	PeopleNear(ctx context.Context, lat, lng float64, categories []string, matchInterests bool) ([]model.PersonNearPlace, error)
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
	// Blocks, when set, keeps "near your place" notifications away from people parted from the host.
	Blocks interface {
		PartedFrom(ctx context.Context, personID uuid.UUID) ([]uuid.UUID, error)
	}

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
	"en": {"pulse": "%d going · %d interested", "moved": "New place: %s", "time": "The time has changed", "cancelled": "This spot was cancelled", "note": "%s", "invite": "%s invites you", "dropped": "%s dropped a spot", "new_spot": "New spot nearby", "from_home": "%s from home", "from_work": "%s from work", "from_star": "%s from your place", "from_named": "%s from %s", "m": "m", "km": "km"},
	"he": {"pulse": "%d מגיעים · %d מתעניינים", "moved": "מקום חדש: %s", "time": "השעה השתנתה", "cancelled": "הספוט בוטל", "note": "%s", "invite": "%s מזמין/ה אותך", "dropped": "%s פתח/ה ספוט", "new_spot": "ספוט חדש בסביבה", "from_home": "%s מהבית", "from_work": "%s מהעבודה", "from_star": "%s מהמקום שלך", "from_named": "%s מ%s", "m": "מ׳", "km": "ק״מ"},
	"ru": {"pulse": "Идут: %d · Интересуются: %d", "moved": "Новое место: %s", "time": "Время изменилось", "cancelled": "Спот отменён", "note": "%s", "invite": "%s приглашает вас", "dropped": "Новый спот от %s", "new_spot": "Новый спот рядом", "from_home": "%s от дома", "from_work": "%s от работы", "from_star": "%s от вашего места", "from_named": "%s от места «%s»", "m": "м", "km": "км"},
	"ar": {"pulse": "%d قادمون · %d مهتمون", "moved": "مكان جديد: %s", "time": "تم تغيير الوقت", "cancelled": "تم إلغاء هذا النشاط", "note": "%s", "invite": "%s يدعوك", "dropped": "%s أضاف نشاطًا", "new_spot": "نشاط جديد بالقرب", "from_home": "%s من البيت", "from_work": "%s من العمل", "from_star": "%s من مكانك", "from_named": "%s من %s", "m": "م", "km": "كم"},
	"es": {"pulse": "%d van · %d interesados", "moved": "Nuevo lugar: %s", "time": "La hora ha cambiado", "cancelled": "Este spot se canceló", "note": "%s", "invite": "%s te invita", "dropped": "%s creó un spot", "new_spot": "Nuevo spot cerca", "from_home": "a %s de casa", "from_work": "a %s del trabajo", "from_star": "a %s de tu lugar", "from_named": "a %s de %s", "m": "m", "km": "km"},
	"fr": {"pulse": "%d viennent · %d intéressés", "moved": "Nouveau lieu : %s", "time": "L'heure a changé", "cancelled": "Ce spot a été annulé", "note": "%s", "invite": "%s vous invite", "dropped": "%s a créé un spot", "new_spot": "Nouveau spot à proximité", "from_home": "à %s de chez vous", "from_work": "à %s du travail", "from_star": "à %s de votre lieu", "from_named": "à %s de %s", "m": "m", "km": "km"},
	"it": {"pulse": "%d vengono · %d interessati", "moved": "Nuovo posto: %s", "time": "L'orario è cambiato", "cancelled": "Questo spot è stato annullato", "note": "%s", "invite": "%s ti invita", "dropped": "%s ha creato uno spot", "new_spot": "Nuovo spot vicino", "from_home": "a %s da casa", "from_work": "a %s dal lavoro", "from_star": "a %s dal tuo posto", "from_named": "a %s da %s", "m": "m", "km": "km"},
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

// SpotNote: the host wrote a note to everyone coming; the note itself is the notification's text.
func (n *Notifications) SpotNote(spot *model.Spot, note string) { n.spotChanged(spot, "note", note) }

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

// SpotPlaced tells people with a place near a new public spot: "Dana dropped a spot" /
// "Walk by the sea · 300 m from home". Call it when a spot gets its first location; lat and lng are it.
func (n *Notifications) SpotPlaced(spot *model.Spot, lat, lng float64) {
	if n == nil || spot.IsPrivate {
		return
	}
	n.mu.Lock()
	matchInterests := n.limits.NearMatchInterests
	n.mu.Unlock()
	n.run("near place", func(ctx context.Context) error {
		people, err := n.nearby.PeopleNear(ctx, lat, lng, spot.Categories, matchInterests)
		if err != nil {
			return err
		}
		var parted []uuid.UUID
		if n.Blocks != nil && spot.OwnerID != nil {
			if parted, err = n.Blocks.PartedFrom(ctx, *spot.OwnerID); err != nil {
				return err
			}
		}
		for _, p := range people {
			if (spot.OwnerID != nil && p.PersonID == *spot.OwnerID) || slices.Contains(parted, p.PersonID) || !n.nearAllowed(p.PersonID) {
				continue
			}
			if _, err := n.notifier.Notify(ctx, p.PersonID, push.KindNearPlace, func(lang string) push.Message {
				title := pushText(lang, "new_spot")
				if spot.Name != "" {
					title = pushText(lang, "dropped", spot.Name)
				}
				from := pushText(lang, "from_"+p.Kind, distanceText(lang, p.Meters))
				if p.Label != "" {
					from = pushText(lang, "from_named", distanceText(lang, p.Meters), p.Label)
				}
				return push.Message{Title: title, Body: spot.Title + " · " + from, Data: spotData(spot.ID)}
			}); err != nil {
				log.Printf("notify %s: %v", push.KindNearPlace, err)
			}
		}
		return nil
	})
}

// distanceText is "300 m" (to the nearest 50) or "1.2 km".
func distanceText(lang string, meters float64) string {
	if meters < 975 {
		return fmt.Sprintf("%d %s", max(50, int(meters/50+0.5)*50), pushText(lang, "m"))
	}
	return fmt.Sprintf("%.1f %s", meters/1000, pushText(lang, "km"))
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

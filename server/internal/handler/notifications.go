package handler

import (
	"context"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/push"
)

// NotifyAudience finds who an event concerns.
type NotifyAudience interface {
	// PeopleGoing is everyone with a live pulse on the spot; with comingOnly, without those who only tapped Maybe.
	PeopleGoing(ctx context.Context, spotID uuid.UUID, comingOnly bool) ([]uuid.UUID, error)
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
	// People gives the name and photo of who pulsed or hosts.
	People interface {
		FindByID(ctx context.Context, id uuid.UUID) (*model.Person, error)
	}
	// PublicURL is the server's own address; pictures in notifications are linked from it.
	PublicURL string
	// Blocks, when set, keeps "near your place" notifications away from people parted from the host.
	Blocks interface {
		PartedFrom(ctx context.Context, personID uuid.UUID) ([]uuid.UUID, error)
	}

	mu        sync.Mutex
	limits    model.NotificationLimits
	lastPulse map[uuid.UUID]time.Time
	// lastInvite is when a host last invited a person: [host, person].
	lastInvite map[[2]uuid.UUID]time.Time
	// lastChange is when the people going to a spot last heard of a change; heldChanges wait to be sent.
	lastChange  map[uuid.UUID]time.Time
	heldChanges map[uuid.UUID]*heldChange
	sentDay     string
	nearSent    map[uuid.UUID]int
	newSent     map[uuid.UUID]int
}

func NewNotifications(notifier PushNotifier, audience NotifyAudience, signals interface {
	CountBySpot(ctx context.Context, spotID uuid.UUID) (model.SignalCounts, error)
}, nearby NearbyPeople) *Notifications {
	return &Notifications{notifier: notifier, audience: audience, signals: signals, nearby: nearby, lastPulse: map[uuid.UUID]time.Time{}, lastInvite: map[[2]uuid.UUID]time.Time{}, lastChange: map[uuid.UUID]time.Time{}, heldChanges: map[uuid.UUID]*heldChange{}, limits: model.DefaultNotificationLimits}
}

// SetLimits changes how often people are notified, from now on.
func (n *Notifications) SetLimits(limits model.NotificationLimits) {
	n.mu.Lock()
	n.limits = limits
	n.mu.Unlock()
}

// Notification texts per app language; English when a language is missing.
var pushTexts = map[string]map[string]string{
	"en": {"is_interested": "%s is interested", "is_going": "%s is going", "is_here": "%s is here", "new_time": "New time: %s", "pulse": "%d going · %d interested", "moved": "New place: %s", "time": "The time has changed", "cancelled": "This spot was cancelled", "note": "%s", "invite": "%s invites you", "dropped": "%s dropped a spot", "new_spot": "New spot nearby", "from_home": "%s from home", "from_work": "%s from work", "from_star": "%s from your place", "from_named": "%s from %s", "m": "m", "km": "km"},
	"he": {"is_interested": "%s מתעניין/ת", "is_going": "%s מגיע/ה", "is_here": "%s כבר כאן", "new_time": "שעה חדשה: %s", "pulse": "%d מגיעים · %d מתעניינים", "moved": "מקום חדש: %s", "time": "השעה השתנתה", "cancelled": "הספוט בוטל", "note": "%s", "invite": "%s מזמין/ה אותך", "dropped": "%s פתח/ה ספוט", "new_spot": "ספוט חדש בסביבה", "from_home": "%s מהבית", "from_work": "%s מהעבודה", "from_star": "%s מהמקום שלך", "from_named": "%s מ%s", "m": "מ׳", "km": "ק״מ"},
	"ru": {"is_interested": "%s интересуется", "is_going": "%s идёт", "is_here": "%s уже здесь", "new_time": "Новое время: %s", "pulse": "Идут: %d · Интересуются: %d", "moved": "Новое место: %s", "time": "Время изменилось", "cancelled": "Спот отменён", "note": "%s", "invite": "%s приглашает вас", "dropped": "Новый спот от %s", "new_spot": "Новый спот рядом", "from_home": "%s от дома", "from_work": "%s от работы", "from_star": "%s от вашего места", "from_named": "%s от места «%s»", "m": "м", "km": "км"},
	"ar": {"is_interested": "%s مهتم", "is_going": "%s قادم", "is_here": "%s هنا", "new_time": "الوقت الجديد: %s", "pulse": "%d قادمون · %d مهتمون", "moved": "مكان جديد: %s", "time": "تم تغيير الوقت", "cancelled": "تم إلغاء هذا النشاط", "note": "%s", "invite": "%s يدعوك", "dropped": "%s أضاف نشاطًا", "new_spot": "نشاط جديد بالقرب", "from_home": "%s من البيت", "from_work": "%s من العمل", "from_star": "%s من مكانك", "from_named": "%s من %s", "m": "م", "km": "كم"},
	"es": {"is_interested": "A %s le interesa", "is_going": "%s va", "is_here": "%s ya está aquí", "new_time": "Nueva hora: %s", "pulse": "%d van · %d interesados", "moved": "Nuevo lugar: %s", "time": "La hora ha cambiado", "cancelled": "Este spot se canceló", "note": "%s", "invite": "%s te invita", "dropped": "%s creó un spot", "new_spot": "Nuevo spot cerca", "from_home": "a %s de casa", "from_work": "a %s del trabajo", "from_star": "a %s de tu lugar", "from_named": "a %s de %s", "m": "m", "km": "km"},
	"fr": {"is_interested": "%s est intéressé(e)", "is_going": "%s vient", "is_here": "%s est sur place", "new_time": "Nouvelle heure : %s", "pulse": "%d viennent · %d intéressés", "moved": "Nouveau lieu : %s", "time": "L'heure a changé", "cancelled": "Ce spot a été annulé", "note": "%s", "invite": "%s vous invite", "dropped": "%s a créé un spot", "new_spot": "Nouveau spot à proximité", "from_home": "à %s de chez vous", "from_work": "à %s du travail", "from_star": "à %s de votre lieu", "from_named": "à %s de %s", "m": "m", "km": "km"},
	"it": {"is_interested": "%s è interessato/a", "is_going": "%s viene", "is_here": "%s è qui", "new_time": "Nuovo orario: %s", "pulse": "%d vengono · %d interessati", "moved": "Nuovo posto: %s", "time": "L'orario è cambiato", "cancelled": "Questo spot è stato annullato", "note": "%s", "invite": "%s ti invita", "dropped": "%s ha creato uno spot", "new_spot": "Nuovo spot vicino", "from_home": "a %s da casa", "from_work": "a %s dal lavoro", "from_star": "a %s dal tuo posto", "from_named": "a %s da %s", "m": "m", "km": "km"},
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

// pulseTitles is the title of a pulse notification by pulse type: 1 interested, 2 going, 3 here.
var pulseTitles = map[int]string{1: "is_interested", 2: "is_going", 3: "is_here"}

// whenText is a time on the phone's clock: "18:30" today, "07.12 18:30" on another day. Empty when
// the phone's time zone is not known.
func whenText(at *time.Time, tz string) string {
	if at == nil || tz == "" {
		return ""
	}
	zone, err := time.LoadLocation(tz)
	if err != nil {
		return ""
	}
	local := at.In(zone)
	if local.Format(time.DateOnly) == time.Now().In(zone).Format(time.DateOnly) {
		return local.Format("15:04")
	}
	return local.Format("02.01 15:04")
}

// dotted joins the parts that are not empty: "Padel · 18:30 · 300 m from home".
func dotted(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(p string) bool { return p == "" }), " · ")
}

// picture is the full address of a stored photo; the Outsy logo when there is none.
func (n *Notifications) picture(photoURL string) string {
	if photoURL == "" {
		photoURL = "/files/app_images/outsy-logo.png"
	}
	return n.PublicURL + photoURL
}

// spotPicture is the spot's photo, or else its host's face.
func (n *Notifications) spotPicture(ctx context.Context, spot *model.Spot) string {
	if spot.PhotoURL == "" && spot.OwnerID != nil {
		if host, err := n.People.FindByID(ctx, *spot.OwnerID); err == nil {
			return n.picture(host.PhotoURL)
		}
	}
	return n.picture(spot.PhotoURL)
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

func (n *Notifications) toAll(ctx context.Context, people []uuid.UUID, except *uuid.UUID, kind string, build func(phone push.Phone) push.Message) {
	for _, id := range people {
		if except != nil && id == *except {
			continue
		}
		if _, err := n.notifier.Notify(ctx, id, kind, build); err != nil {
			log.Printf("notify %s: %v", kind, err)
		}
	}
}

// PulseRaised tells the host who pulsed, with their message and how many people are coming:
// "Dana is going" / "See you there!" / "Volleyball · 2 going · 1 interested". At most once per spot
// every 10 minutes, except that a pulse with a message always gets through.
func (n *Notifications) PulseRaised(spot *model.Spot, personID uuid.UUID, pulseType int, message string) {
	if n == nil || spot.OwnerID == nil {
		return
	}
	n.mu.Lock()
	quiet := message == "" && time.Since(n.lastPulse[spot.ID]) < time.Duration(n.limits.PulseQuietMinutes)*time.Minute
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
		person, err := n.People.FindByID(ctx, personID)
		if err != nil {
			return err
		}
		image := n.picture(person.PhotoURL)
		_, err = n.notifier.Notify(ctx, *spot.OwnerID, push.KindPulse, func(phone push.Phone) push.Message {
			body := dotted(spot.Title, pushText(phone.Lang, "pulse", counts.Committed+counts.Here, counts.Interested))
			if message != "" {
				body = message + "\n" + body
			}
			return push.Message{Title: pushText(phone.Lang, pulseTitles[pulseType], person.Name), Body: body, Image: image, Data: spotData(spot.ID)}
		})
		return err
	})
}

// changeGather is how long a change waits for more of the same save: the app saves a new time and a
// new place as two requests, and they belong in one notification.
const changeGather = 20 * time.Second

// changeParts are the parts of a change notification, in the order they are shown; maybeHears are the
// ones people who only tapped Maybe get.
var (
	changeParts = []string{"cancelled", "time", "moved", "note"}
	maybeHears  = []string{"cancelled", "time"}
)

type changeText = func(phone push.Phone) string

// heldChange is what the host changed on a spot since the last notification: the latest text per part.
type heldChange struct {
	spot  *model.Spot
	texts map[string]changeText
}

// spotChanged collects what the host changes and tells the people with a live pulse once: shortly
// after the first change, then at most every limits.ChangeQuietMinutes, each time with the latest
// time, place and note. A cancellation goes out at once and drops whatever was waiting.
func (n *Notifications) spotChanged(spot *model.Spot, what string, text changeText) {
	if n == nil {
		return
	}
	if what == "cancelled" {
		n.mu.Lock()
		delete(n.heldChanges, spot.ID)
		n.mu.Unlock()
		n.sendChange(spot, map[string]changeText{what: text})
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if held := n.heldChanges[spot.ID]; held != nil {
		held.spot, held.texts[what] = spot, text
		return
	}
	n.heldChanges[spot.ID] = &heldChange{spot: spot, texts: map[string]changeText{what: text}}
	quiet := time.Duration(n.limits.ChangeQuietMinutes)*time.Minute - time.Since(n.lastChange[spot.ID])
	time.AfterFunc(max(changeGather, quiet), func() { n.flushChange(spot.ID) })
}

// flushChange sends what is waiting for the spot, if anything still is.
func (n *Notifications) flushChange(spotID uuid.UUID) {
	n.mu.Lock()
	held := n.heldChanges[spotID]
	delete(n.heldChanges, spotID)
	n.lastChange[spotID] = time.Now()
	n.mu.Unlock()
	if held != nil {
		n.sendChange(held.spot, held.texts)
	}
}

// sendChange tells the people with a live pulse on the spot, one line per part. People who only
// tapped Maybe get the parts in maybeHears. The people are read before the job starts, because a
// cancelled spot loses its pulses.
func (n *Notifications) sendChange(spot *model.Spot, texts map[string]changeText) {
	everyone, err := n.audience.PeopleGoing(context.Background(), spot.ID, false)
	if err != nil {
		log.Printf("notify spot change: %v", err)
		return
	}
	coming, err := n.audience.PeopleGoing(context.Background(), spot.ID, true)
	if err != nil {
		log.Printf("notify spot change: %v", err)
		return
	}
	n.run("spot change", func(ctx context.Context) error {
		image := n.spotPicture(ctx, spot)
		for _, id := range everyone {
			parts := changeParts
			if !slices.Contains(coming, id) {
				parts = maybeHears
			}
			parts = slices.DeleteFunc(slices.Clone(parts), func(part string) bool { return texts[part] == nil })
			if len(parts) == 0 || (spot.OwnerID != nil && id == *spot.OwnerID) {
				continue
			}
			if _, err := n.notifier.Notify(ctx, id, push.KindSpotChange, func(phone push.Phone) push.Message {
				lines := make([]string, len(parts))
				for i, part := range parts {
					lines[i] = texts[part](phone)
				}
				return push.Message{Title: spot.Title, Body: strings.Join(lines, "\n"), Image: image, Data: spotData(spot.ID)}
			}); err != nil {
				log.Printf("notify %s: %v", push.KindSpotChange, err)
			}
		}
		return nil
	})
}

// SpotMoved: the host changed the place.
func (n *Notifications) SpotMoved(spot *model.Spot, place string) {
	n.spotChanged(spot, "moved", func(phone push.Phone) string { return pushText(phone.Lang, "moved", place) })
}

// SpotTimeChanged: the host changed when it starts; start is the new time.
func (n *Notifications) SpotTimeChanged(spot *model.Spot, start time.Time) {
	n.spotChanged(spot, "time", func(phone push.Phone) string {
		if when := whenText(&start, phone.TZ); when != "" {
			return pushText(phone.Lang, "new_time", when)
		}
		return pushText(phone.Lang, "time")
	})
}

// SpotNote: the host wrote a note to everyone coming; the note itself is the notification's text.
func (n *Notifications) SpotNote(spot *model.Spot, note string) {
	n.spotChanged(spot, "note", func(push.Phone) string { return note })
}

// SpotCancelled: the host removed the spot. Call it before the spot is removed.
func (n *Notifications) SpotCancelled(spot *model.Spot) {
	n.spotChanged(spot, "cancelled", func(phone push.Phone) string { return pushText(phone.Lang, "cancelled") })
}

// SpotDropped invites the members of the circles the spot was dropped for: "Dana invites you" /
// "Coffee · 18:30". The spot is the new one: its ID, owner, host name (Name), title and start.
func (n *Notifications) SpotDropped(spot *model.Spot, circleIDs []uuid.UUID) {
	if n == nil || len(circleIDs) == 0 {
		return
	}
	ownerID := *spot.OwnerID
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
		image := n.spotPicture(ctx, spot)
		n.toAll(ctx, invited, nil, push.KindCircleSpot, func(phone push.Phone) push.Message {
			return push.Message{Title: pushText(phone.Lang, "invite", spot.Name), Body: dotted(spot.Title, whenText(spot.EventStart, phone.TZ)), Image: image, Data: spotData(spot.ID)}
		})
		return nil
	})
}

// SpotPlaced tells people with a place near a new public spot: "Dana dropped a spot" /
// "Walk by the sea · 18:30 · 300 m from home". Call it when a spot gets its first location; lat and lng are it.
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
		image := n.spotPicture(ctx, spot)
		for _, p := range people {
			if (spot.OwnerID != nil && p.PersonID == *spot.OwnerID) || slices.Contains(parted, p.PersonID) || !n.nearAllowed(p.PersonID) {
				continue
			}
			if _, err := n.notifier.Notify(ctx, p.PersonID, push.KindNearPlace, func(phone push.Phone) push.Message {
				lang := phone.Lang
				title := pushText(lang, "new_spot")
				if spot.Name != "" {
					title = pushText(lang, "dropped", spot.Name)
				}
				from := pushText(lang, "from_"+p.Kind, distanceText(lang, p.Meters))
				if p.Label != "" {
					from = pushText(lang, "from_named", distanceText(lang, p.Meters), p.Label)
				}
				return push.Message{Title: title, Body: dotted(spot.Title, whenText(spot.EventStart, phone.TZ), from), Image: image, Data: spotData(spot.ID)}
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

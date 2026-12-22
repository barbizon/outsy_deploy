package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/safety"
)

// Codes the app turns into its own texts.
const (
	codeTextRefused = "TEXT_REFUSED"
	codeConsent     = "CONSENT_REQUIRED"
	codeUnderAge    = "UNDER_AGE"
)

// SafetyStore keeps reports, held spots, waiting photos and the settings.
type SafetyStore interface {
	Settings(ctx context.Context) (model.SafetySettings, error)
	SaveSettings(ctx context.Context, s model.SafetySettings) error
	Add(ctx context.Context, rep model.Report) error
	HoldSpot(ctx context.Context, spotID uuid.UUID) error
	HoldIfReported(ctx context.Context, spotID uuid.UUID, people int) (bool, error)
	ReleaseSpot(ctx context.Context, spotID uuid.UUID) error
	List(ctx context.Context, open bool, page, pageSize int) ([]model.Report, int, error)
	Find(ctx context.Context, id uuid.UUID) (*model.Report, error)
	Close(ctx context.Context, rep *model.Report, outcome, by string) error
	AddPhoto(ctx context.Context, spotID, personID *uuid.UUID, url string) (string, error)
	SettlePhoto(ctx context.Context, rep *model.Report, approve bool) (string, error)
}

// Safety checks what people post, takes their reports and lets the team act on them.
// A nil *Safety lets everything through.
type Safety struct {
	store   SafetyStore
	persons interface {
		SetConsent(ctx context.Context, id uuid.UUID, termsVersion int) error
		SetLocked(ctx context.Context, id uuid.UUID, locked bool) error
	}
	spots interface {
		FindByID(ctx context.Context, id uuid.UUID) (*model.Spot, error)
		Delete(ctx context.Context, id uuid.UUID) error
	}
	circles interface {
		GetCirclesForSpot(ctx context.Context, spotID uuid.UUID) ([]uuid.UUID, error)
	}
	files interface{ DeleteURL(urlPath string) error }

	Notify *Notifications
	// Mail sends the team an email; nil or an error leaves the console as the only place to see it.
	Mail func(ctx context.Context, to, subject, body string) error

	mu       sync.RWMutex
	settings model.SafetySettings
	lists    safety.Lists
}

func NewSafety(store SafetyStore, persons interface {
	SetConsent(ctx context.Context, id uuid.UUID, termsVersion int) error
	SetLocked(ctx context.Context, id uuid.UUID, locked bool) error
}, spots interface {
	FindByID(ctx context.Context, id uuid.UUID) (*model.Spot, error)
	Delete(ctx context.Context, id uuid.UUID) error
}, circles interface {
	GetCirclesForSpot(ctx context.Context, spotID uuid.UUID) ([]uuid.UUID, error)
}, files interface{ DeleteURL(urlPath string) error }) (*Safety, error) {
	settings, err := store.Settings(context.Background())
	if err != nil {
		return nil, err
	}
	s := &Safety{store: store, persons: persons, spots: spots, circles: circles, files: files}
	s.apply(settings)
	return s, nil
}

func (s *Safety) apply(settings model.SafetySettings) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settings, s.lists = settings, safety.NewLists(settings.RefuseWords, settings.ReviewWords)
}

func (s *Safety) current() (model.SafetySettings, safety.Lists) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings, s.lists
}

// writeCoded is writeError with a code the app understands.
func writeCoded(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	resp := model.ErrResponse(msg)
	resp.OutsyCode = code
	json.NewEncoder(w).Encode(resp)
}

func writeRefused(w http.ResponseWriter) {
	writeCoded(w, http.StatusUnprocessableEntity, codeTextRefused, "this text isn't allowed on OUTSY, please change it")
}

// checkPost checks what everyone nearby can read. ok is false when it was refused and answered;
// found is what the team has to look at, "" when nothing.
func (s *Safety) checkPost(w http.ResponseWriter, r *http.Request, texts ...string) (found string, ok bool) {
	if s == nil || IsAdmin(r) {
		return "", true
	}
	_, lists := s.current()
	return answer(w, lists.Post(texts...))
}

// checkWords checks names and private texts against the word lists only: a phone number is fine there.
func (s *Safety) checkWords(w http.ResponseWriter, r *http.Request, texts ...string) (found string, ok bool) {
	if s == nil || IsAdmin(r) {
		return "", true
	}
	_, lists := s.current()
	return answer(w, lists.Words(texts...))
}

func answer(w http.ResponseWriter, v safety.Verdict) (string, bool) {
	switch v.Level {
	case safety.Refuse:
		writeRefused(w)
		return "", false
	case safety.Review:
		return v.Found, true
	}
	return "", true
}

// noteText files a text that went through but holds a word to look at. Nothing when found is "".
func (s *Safety) noteText(ctx context.Context, found, text string, spotID, personID *uuid.UUID) {
	if s == nil || found == "" {
		return
	}
	if err := s.store.Add(ctx, model.Report{Kind: model.ReportByCheck, Reason: found, SpotID: spotID, PersonID: personID, Content: text}); err != nil {
		log.Printf("safety: %v", err)
	}
}

// heldForReview files a held spot and tells the team.
func (s *Safety) heldForReview(ctx context.Context, spotID uuid.UUID, found string) {
	if err := s.store.Add(ctx, model.Report{Kind: model.ReportByCheck, Reason: found, SpotID: &spotID}); err != nil {
		log.Printf("safety: %v", err)
	}
	s.alert("A spot is waiting for your review", "A new or changed spot is hidden until you review it.")
}

// alert emails the team. It names nobody: the details are in the console.
func (s *Safety) alert(subject, body string) {
	settings, _ := s.current()
	if s.Mail == nil || settings.AlertEmail == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := s.Mail(ctx, settings.AlertEmail, "OUTSY: "+subject, body+"\n\nOpen the console, Reports."); err != nil {
			log.Printf("safety: alert email: %v", err)
		}
	}()
}

// RequireConsent lets only people who confirmed 18+ and accepted the current Terms post, once the
// team turned that on.
func (s *Safety) RequireConsent(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if settings, _ := s.current(); settings.RequireTerms {
			if e := AppEntityFromContext(r.Context()); e != nil && !e.Consented {
				writeCoded(w, http.StatusForbidden, codeConsent, "please update OUTSY, then confirm your age and accept the Terms")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// refuseMinor answers and returns true when the birth date is wrong or under model.MinAge.
func refuseMinor(w http.ResponseWriter, birthDate string) bool {
	adult, err := model.IsAdult(birthDate, time.Now())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return true
	}
	if !adult {
		writeCoded(w, http.StatusForbidden, codeUnderAge, "OUTSY is for people aged 18 and over")
	}
	return !adult
}

// Consent records that the caller is an adult and accepts the Terms.
func (s *Safety) Consent(w http.ResponseWriter, r *http.Request) {
	me := callerPersonID(r)
	if me == nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}
	var req model.ConsentRequest
	if err := decodeJSON(r, &req); err != nil || req.TermsVersion < model.TermsVersion {
		writeError(w, http.StatusBadRequest, "accept the current Terms")
		return
	}
	if refuseMinor(w, req.BirthDate) {
		return
	}
	if err := s.persons.SetConsent(r.Context(), *me, req.TermsVersion); err != nil {
		log.Printf("safety: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to save")
		return
	}
	writeNoContent(w)
}

// Report takes a person's report about a spot or another person.
func (s *Safety) Report(w http.ResponseWriter, r *http.Request) {
	me := callerPersonID(r)
	if me == nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}
	var req model.CreateReportRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.PersonID != nil {
		req.SpotID = nil // about the person, says nothing against the spot
	}
	urgent := model.ReportReasons[req.Reason]
	if err := s.store.Add(r.Context(), model.Report{Kind: model.ReportByUser, Reason: req.Reason, Urgent: urgent, ReporterID: me, SpotID: req.SpotID, PersonID: req.PersonID}); err != nil {
		log.Printf("safety: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to send the report")
		return
	}
	if req.SpotID != nil {
		settings, _ := s.current()
		if _, err := s.store.HoldIfReported(r.Context(), *req.SpotID, settings.HideAfter); err != nil {
			log.Printf("safety: %v", err)
		}
	}
	if urgent {
		s.alert("Urgent report", "Someone reported danger or a person under 18.")
	}
	writeJSON(w, http.StatusCreated, nil)
}

// List gives the console the open reports, or the handled ones with ?state=done.
func (s *Safety) List(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	page, pageSize := 1, 20
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 0 {
		page = p
	}
	if ps, err := strconv.Atoi(r.URL.Query().Get("page_size")); err == nil && ps > 0 && ps <= 100 {
		pageSize = ps
	}
	reports, total, err := s.store.List(r.Context(), r.URL.Query().Get("state") != "done", page, pageSize)
	if err != nil {
		log.Printf("safety: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list reports")
		return
	}
	writeJSON(w, http.StatusOK, model.OKPagedResponse(reports, total, page, pageSize))
}

// Resolve carries out what the team decided about a report.
func (s *Safety) Resolve(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	var req struct {
		Action string `json:"action"`
	}
	if err != nil || decodeJSON(r, &req) != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	rep, err := s.store.Find(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "report not found")
		return
	}
	if rep.HandledAt != nil {
		writeError(w, http.StatusConflict, "this report was already handled")
		return
	}
	if err := s.act(r.Context(), rep, req.Action, UserFromContext(r.Context()).Name); err != nil {
		log.Printf("safety: %s: %v", req.Action, err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeNoContent(w)
}

// act does the action and closes the report. Removing a spot closes first: the deleted spot takes
// its id out of the reports.
func (s *Safety) act(ctx context.Context, rep *model.Report, action, by string) error {
	switch {
	case action == model.ActionDismiss && rep.Kind != model.ReportPhoto:
		if rep.SpotID != nil && rep.SpotHeld {
			if err := s.release(ctx, *rep.SpotID); err != nil {
				return err
			}
		}
	case action == model.ActionRemoveSpot && rep.SpotID != nil:
		spot, err := s.spots.FindByID(ctx, *rep.SpotID)
		if err != nil {
			return err
		}
		if err := s.store.Close(ctx, rep, action, by); err != nil {
			return err
		}
		s.Notify.SpotCancelled(spot)
		if err := s.spots.Delete(ctx, spot.ID); err != nil {
			return err
		}
		for _, url := range []string{spot.PhotoURL, rep.PhotoURL} {
			s.drop(url)
		}
		return nil
	case action == model.ActionLockPerson && rep.PersonID != nil:
		if err := s.persons.SetLocked(ctx, *rep.PersonID, true); err != nil {
			return err
		}
	case (action == model.ActionApprovePhoto || action == model.ActionRejectPhoto) && rep.Kind == model.ReportPhoto:
		unused, err := s.store.SettlePhoto(ctx, rep, action == model.ActionApprovePhoto)
		if err != nil {
			return err
		}
		s.drop(unused)
	default:
		return errors.New("this action doesn't fit the report")
	}
	return s.store.Close(ctx, rep, action, by)
}

// release shows a held spot again. One held since it was dropped is announced now.
func (s *Safety) release(ctx context.Context, spotID uuid.UUID) error {
	spot, err := s.spots.FindByID(ctx, spotID)
	if err != nil {
		return err
	}
	if err := s.store.ReleaseSpot(ctx, spotID); err != nil {
		return err
	}
	if !spot.Unannounced || !spot.Active || spot.ArchivedAt != nil || (spot.EventEnd != nil && spot.EventEnd.Before(time.Now())) {
		return nil
	}
	circleIDs, err := s.circles.GetCirclesForSpot(ctx, spotID)
	if err != nil {
		return err
	}
	s.Notify.SpotDropped(spot, circleIDs)
	if spot.Lat != nil {
		s.Notify.SpotPlaced(spot, *spot.Lat, *spot.Lng)
	}
	return nil
}

// drop deletes a photo file nobody shows any more.
func (s *Safety) drop(url string) {
	if url == "" {
		return
	}
	if err := s.files.DeleteURL(url); err != nil {
		log.Printf("safety: delete photo: %v", err)
	}
}

func (s *Safety) GetSettings(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	settings, _ := s.current()
	writeJSON(w, http.StatusOK, settings)
}

// SaveSettings applies the new settings at once.
func (s *Safety) SaveSettings(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}
	var settings model.SafetySettings
	if err := decodeJSON(r, &settings); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := settings.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.SaveSettings(r.Context(), settings); err != nil {
		log.Printf("safety: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to save")
		return
	}
	s.apply(settings)
	writeNoContent(w)
}

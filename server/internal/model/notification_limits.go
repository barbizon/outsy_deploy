package model

import "errors"

// NotificationLimits is how often people are notified. Admins edit it in the console.
type NotificationLimits struct {
	// InviteQuietMinutes: after a circle invite, a person hears nothing more from that host for this long.
	InviteQuietMinutes int `json:"invite_quiet_minutes"`
	// NewSpotDaily: the most new-spot notifications (circle invites and "near your place") a person gets in a day.
	NewSpotDaily int `json:"new_spot_daily"`
	// NearPlaceDaily: the most "near your place" notifications a person gets in a day.
	NearPlaceDaily int `json:"near_place_daily"`
	// PulseQuietMinutes: after "people are coming", a host hears nothing more about that spot for this long.
	PulseQuietMinutes int `json:"pulse_quiet_minutes"`
	// ChangeQuietMinutes: after "the host changed something", the people going hear nothing more about
	// that spot for this long; then they get the latest time, place and note in one notification.
	ChangeQuietMinutes int `json:"change_quiet_minutes"`
	// NearMatchInterests: "near your place" only for spots that fit the person's interests
	// (people who chose none still hear about all). Off: every new public spot nearby.
	NearMatchInterests bool `json:"near_match_interests"`
}

// DefaultNotificationLimits are the limits of a new database.
var DefaultNotificationLimits = NotificationLimits{InviteQuietMinutes: 10, NewSpotDaily: 10, NearPlaceDaily: 5, PulseQuietMinutes: 10, ChangeQuietMinutes: 5}

func (l NotificationLimits) Validate() error {
	for _, v := range []int{l.InviteQuietMinutes, l.NewSpotDaily, l.NearPlaceDaily, l.PulseQuietMinutes, l.ChangeQuietMinutes} {
		if v < 0 || v > 1440 {
			return errors.New("each limit must be between 0 and 1440")
		}
	}
	return nil
}

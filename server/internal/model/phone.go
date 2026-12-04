package model

import (
	"errors"
	"strings"

	"github.com/nyaruka/phonenumbers"
)

var defaultPhoneRegion = "IL"

// SetDefaultPhoneRegion sets the region (ISO 3166-1 alpha-2) used to parse
// phone numbers typed without a country code. Call once at startup.
func SetDefaultPhoneRegion(region string) {
	defaultPhoneRegion = strings.ToUpper(strings.TrimSpace(region))
}

// ErrInvalidPhone is returned by NormalizePhone for numbers that don't parse or aren't valid.
var ErrInvalidPhone = errors.New("invalid phone number")

// NormalizePhone parses raw using the default region and returns it in E.164
// (e.g. "+972542355525"). Numbers that are not valid are rejected.
func NormalizePhone(raw string) (string, error) {
	num, err := phonenumbers.Parse(strings.TrimSpace(raw), defaultPhoneRegion)
	if err != nil || !phonenumbers.IsValidNumber(num) {
		return "", ErrInvalidPhone
	}
	return phonenumbers.Format(num, phonenumbers.E164), nil
}

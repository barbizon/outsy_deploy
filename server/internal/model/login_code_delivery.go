package model

import (
	"errors"
	"strings"
)

// Ways a login code reaches a person.
const (
	CodeByApp    = "app"    // handed to the app, no email (does not prove the address)
	CodeByScript = "script" // email through a Google Apps Script web app
	CodeBySMTP   = "smtp"   // email through the mail server in the SMTP_* settings
)

// LoginCodeDelivery is how login codes are delivered. Admins edit it in the console.
type LoginCodeDelivery struct {
	Method    string `json:"method"`
	ScriptURL string `json:"script_url"`
	ScriptKey string `json:"script_key"`
}

func (d LoginCodeDelivery) Validate() error {
	switch d.Method {
	case CodeByApp, CodeBySMTP:
	case CodeByScript:
		if !strings.HasPrefix(d.ScriptURL, "https://") || d.ScriptKey == "" {
			return errors.New("the script method needs its https address and key")
		}
	default:
		return errors.New("method must be app, script or smtp")
	}
	return nil
}

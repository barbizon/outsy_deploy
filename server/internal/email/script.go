package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

var scriptClient = &http.Client{Timeout: 30 * time.Second}

// SendCodeByScript emails a login code with SendByScript.
func SendCodeByScript(ctx context.Context, url, key, to, code string) error {
	subject, body := codeMessage(code)
	return SendByScript(ctx, url, key, to, subject, body)
}

// SendByScript emails plain text through a Google Apps Script web app: the script runs as a Gmail
// account and sends the mail itself, so no mail port is needed. key is the secret the script checks.
func SendByScript(ctx context.Context, url, key, to, subject, body string) error {
	payload, _ := json.Marshal(map[string]string{"key": key, "to": to, "subject": subject, "body": body})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("script request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := scriptClient.Do(req)
	if err != nil {
		return fmt.Errorf("script call: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	var answer struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil {
		return fmt.Errorf("script answered %d, not the expected reply (is it deployed for \"Anyone\"?)", res.StatusCode)
	}
	if !answer.OK {
		return fmt.Errorf("script refused: %s", answer.Error)
	}
	return nil
}

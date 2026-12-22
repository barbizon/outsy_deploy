package handler

import (
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// The app's link scheme and Android package (mobile/app.json).
const (
	appScheme  = "spot-dispatch"
	appPackage = "com.outsy.dispatch"
)

// spotLinkPage is what a shared spot link opens in a browser: a button that opens the spot in the
// app, and one to get the app. Chrome on Android follows the intent: link into the installed app.
var spotLinkPage = template.Must(template.New("spot").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}} · OUTSY</title>
<meta property="og:title" content="{{.Title}} · OUTSY">
<meta property="og:description" content="Join me on OUTSY">
<style>
body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;background:#F5F7FA;font-family:system-ui,-apple-system,sans-serif;color:#1A1A2E}
main{width:min(88vw,360px);background:#fff;border-radius:22px;padding:28px 22px;text-align:center;box-shadow:0 10px 30px rgba(0,0,0,.08)}
.logo{font-weight:800;letter-spacing:3px;color:#1B73E8;font-size:18px}
h1{font-size:24px;margin:14px 0 6px}
p{color:#6B7280;margin:0 0 22px;font-size:15px;line-height:1.4}
a{display:block;padding:15px;border-radius:14px;font-weight:700;font-size:16px;text-decoration:none;margin-top:10px}
.open{background:#F97316;color:#fff}
.get{background:#EEF4FE;color:#1B73E8}
</style></head><body><main>
<div class="logo">OUTSY</div>
<h1>📍 {{.Title}}</h1>
<p>You are invited to a spot on OUTSY.<br>New here? Get the app, then tap this link again.</p>
<a class="open" href="{{.Open}}">Open in OUTSY</a>
<a class="get" href="/">Get the app</a>
</main></body></html>`))

// SpotLink serves the page behind a shared spot link (/s/{spotId}). A private spot's name is not shown.
func (h *SpotHandler) SpotLink(w http.ResponseWriter, r *http.Request) {
	spotID, err := uuid.Parse(chi.URLParam(r, "spotId"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	title := "A spot"
	if public, err := h.repo.CanSee(r.Context(), spotID, uuid.Nil); err == nil && public {
		if spot, err := h.repo.FindByID(r.Context(), spotID); err == nil && spot.Title != "" {
			title = spot.Title
		}
	}
	open := "intent://spot/" + spotID.String() + "#Intent;scheme=" + appScheme + ";package=" + appPackage + ";end"
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	spotLinkPage.Execute(w, map[string]any{"Title": title, "Open": template.URL(open)})
}

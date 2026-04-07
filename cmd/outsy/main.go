package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/config"
	"github.com/outsy/server/internal/db"
	"github.com/outsy/server/internal/email"
	"github.com/outsy/server/internal/filestore"
	"github.com/outsy/server/internal/handler"
	"github.com/outsy/server/internal/repository"
	"github.com/outsy/server/migrations"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(context.Background(), pool, migrations.FS); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	log.Println("migrations applied successfully")

	// Create files directories
	for _, dir := range []string{"photos", "exports"} {
		if err := os.MkdirAll(filepath.Join(cfg.FilesDir, dir), 0755); err != nil {
			log.Fatalf("failed to create files/%s dir: %v", dir, err)
		}
	}
	log.Printf("files directory: %s", cfg.FilesDir)

	files := filestore.New(cfg.FilesDir)

	spotRepo := repository.NewSpotRepository(pool)
	personRepo := repository.NewPersonRepository(pool)
	signalRepo := repository.NewSignalRepository(pool)
	signalHistoryRepo := repository.NewSignalHistoryRepository(pool)
	ratingRepo := repository.NewRatingRepository(pool)
	favoriteRepo := repository.NewFavoriteRepository(pool)
	authRepo := repository.NewAdminUserRepository(pool)
	appTokenRepo := repository.NewAppTokenRepository(pool)

	emailSender := email.NewSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPFrom, cfg.SMTPPassword)

	spotHandler := handler.NewSpotHandler(spotRepo)
	personHandler := handler.NewPersonHandler(personRepo, spotRepo)
	signalHandler := handler.NewSignalHandler(signalRepo, spotRepo)
	signalHistoryHandler := handler.NewSignalHistoryHandler(signalHistoryRepo, files)
	ratingHandler := handler.NewRatingHandler(ratingRepo, spotRepo)
	favoriteHandler := handler.NewFavoriteHandler(favoriteRepo, spotRepo)
	authHandler := handler.NewAuthHandler(authRepo, cfg.IsProduction(), cfg.SessionMaxAge)
	appAuthHandler := handler.NewAppAuthHandler(spotRepo, personRepo, appTokenRepo, emailSender)
	photoHandler := handler.NewPhotoHandler(pool, files)

	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second)) // API-02: per-request timeout
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// API-01: global rate limit — 100 requests/minute per IP
	r.Use(httprate.LimitByIP(100, time.Minute))

	// Static file serving for uploads and exports
	filesServer := http.StripPrefix("/files/", http.FileServer(http.Dir(cfg.FilesDir)))
	r.Handle("/files/*", filesServer)

	// Infrastructure endpoints (no version prefix)
	r.Get("/service-metadata", serviceMetadataHandler(cfg))
	r.Get("/health", healthHandler(pool))

	// API-04: versioned API routes
	r.Route("/api/v1", func(api chi.Router) {

		// Public auth endpoints (admin console)
		api.Post("/auth/login", authHandler.Login)
		api.Get("/auth/me", authHandler.Me)
		api.Post("/auth/logout", authHandler.Logout)

		// Public app auth endpoints (mobile app)
		api.Post("/app/auth", appAuthHandler.Authenticate)
		api.Post("/app/auth/verify", appAuthHandler.Verify)

		// All other routes require authentication (admin cookie OR app bearer token)
		api.Group(func(protected chi.Router) {
			protected.Use(handler.RequireAuth(authRepo, appTokenRepo, personRepo))

			// API-01: stricter rate limit on write endpoints
			writeLimit := httprate.LimitByIP(30, time.Minute)

			// API-01: strictest rate limit on registration
			registerLimit := httprate.LimitByIP(5, time.Minute)

			// Spots
			protected.Get("/spots", spotHandler.List)
			protected.Get("/spots/lookup", spotHandler.Lookup)
			protected.With(registerLimit).Post("/spots/register", spotHandler.Register)
			protected.Get("/spots/{spotId}", spotHandler.Get)
			protected.With(writeLimit).Put("/spots/{spotId}", spotHandler.Update)
			protected.With(writeLimit).Put("/spots/{spotId}/status", spotHandler.UpdateStatus)
			protected.With(writeLimit).Post("/spots/{spotId}/location", spotHandler.UpdateLocation)
			protected.Get("/spots/nearby", spotHandler.FindNearby)
			protected.Get("/spots/{spotId}/signals", signalHandler.FindBySpot)
			protected.Get("/spots/{spotId}/ratings/summary", ratingHandler.GetSpotSummary)
			protected.With(writeLimit).Post("/spots/{spotId}/photo", photoHandler.UploadSpotPhoto)

			// Persons
			protected.Get("/persons", personHandler.List)
			protected.Get("/persons/lookup", personHandler.Lookup)
			protected.With(registerLimit).Post("/persons/register", personHandler.Register)
			protected.Get("/persons/{personId}", personHandler.Get)
			protected.With(writeLimit).Put("/persons/{personId}", personHandler.Update)
			protected.Get("/persons/{personId}/activities", personHandler.ListActivities)
			protected.With(writeLimit).Post("/persons/{personId}/activities", personHandler.CreateActivity)
			protected.With(writeLimit).Delete("/persons/{personId}/activities/{spotId}", personHandler.ArchiveActivity)
			protected.Get("/persons/{personId}/signals", signalHandler.FindByPerson)
			protected.Get("/persons/{personId}/favorites", favoriteHandler.List)
			protected.With(writeLimit).Delete("/persons/{personId}/favorites/{spotId}", favoriteHandler.Remove)
			protected.With(writeLimit).Put("/persons/{personId}/locked", personHandler.SetLocked)
			protected.With(writeLimit).Put("/persons/{personId}/unprotect-phone", personHandler.UnprotectPhone)
			protected.With(writeLimit).Post("/persons/{personId}/photo", photoHandler.UploadPersonPhoto)

			// Signals
			protected.With(writeLimit).Post("/signals", signalHandler.RaiseSignal)
			protected.Post("/signals/history/move", signalHistoryHandler.MoveToHistory)
			protected.Delete("/signals/history/clean", signalHistoryHandler.CleanHistory)
			protected.Get("/signals/history", signalHistoryHandler.List)
			protected.With(writeLimit).Delete("/signals/{signalId}", signalHandler.CancelSignal)

			// Ratings
			protected.With(writeLimit).Post("/ratings", ratingHandler.Create)
			protected.Get("/ratings", ratingHandler.List)
			protected.With(writeLimit).Delete("/ratings/{ratingId}", ratingHandler.Delete)

			// Favorites
			protected.With(writeLimit).Post("/favorites", favoriteHandler.Add)
		})
	})

	srv := &http.Server{Addr: cfg.Addr(), Handler: r}

	go func() {
		log.Printf("server starting on %s", cfg.Addr())
		if err = srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	srv.Shutdown(shutdownCtx)
}

// serviceMetadataHandler returns base64-encoded JSON config.
// API URL includes the /api/v1 prefix so persons use versioned routes.
func serviceMetadataHandler(cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiURL := cfg.APIBaseURL + "/api/v1"
		meta := map[string]string{
			"api_base_url":    apiURL,
			"app_min_version": cfg.AppMinVersion,
		}
		jsonBytes, err := json.Marshal(meta)
		if err != nil {
			log.Printf("service-metadata marshal error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		encoded := base64.StdEncoding.EncodeToString(jsonBytes)
		w.Header().Set("Content-Type", "text/plain")
		if _, err := w.Write([]byte(encoded)); err != nil {
			log.Printf("service-metadata write error: %v", err)
		}
	}
}

// healthHandler pings the database to verify connectivity (API-03).
func healthHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			if _, err := w.Write([]byte(`{"status":"degraded","database":"unreachable"}`)); err != nil {
				log.Printf("health write error: %v", err)
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`{"status":"ok","database":"connected"}`)); err != nil {
			log.Printf("health write error: %v", err)
		}
	}
}

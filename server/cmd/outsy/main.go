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
	"strings"
	"syscall"
	"time"
	// The hosting image has no time zone files; notifications show times on each phone's clock.
	_ "time/tzdata"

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
	"github.com/outsy/server/internal/mapbuild"
	"github.com/outsy/server/internal/model"
	"github.com/outsy/server/internal/push"
	"github.com/outsy/server/internal/repository"
	"github.com/outsy/server/migrations"
)

func main() {
	cfg := config.Load()
	model.SetDefaultPhoneRegion(cfg.PhoneDefaultRegion)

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

	if err := db.BackfillPhones(context.Background(), pool); err != nil {
		log.Fatalf("failed to backfill phones: %v", err)
	}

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
	authRepo := repository.NewAdminUserRepository(pool)
	appTokenRepo := repository.NewAppTokenRepository(pool)
	circleRepo := repository.NewCircleRepository(pool)
	feedbackRepo := repository.NewFeedbackRepository(pool)

	emailSender := email.NewSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPFrom, cfg.SMTPPassword)

	spotHandler := handler.NewSpotHandler(spotRepo)
	personHandler := handler.NewPersonHandler(personRepo, files, spotRepo)
	signalHandler := handler.NewSignalHandler(signalRepo, spotRepo)
	signalHistoryHandler := handler.NewSignalHistoryHandler(signalHistoryRepo, files)
	ratingHandler := handler.NewRatingHandler(ratingRepo, spotRepo)
	authHandler := handler.NewAuthHandler(authRepo, cfg.IsProduction(), cfg.SessionMaxAge)
	serverCodeMethod := model.CodeBySMTP
	if cfg.LoginCodeInApp {
		serverCodeMethod = model.CodeByApp
	}
	loginCodeHandler := handler.NewLoginCodeDeliveryHandler(repository.NewLoginCodeDeliveryRepository(pool), emailSender, serverCodeMethod)
	appAuthHandler := handler.NewAppAuthHandler(personRepo, appTokenRepo, loginCodeHandler)
	safetyRepo := repository.NewSafetyRepository(pool)
	photoHandler := handler.NewPhotoHandler(pool, files, safetyRepo)
	circleHandler := handler.NewCircleHandler(circleRepo)
	feedbackHandler := handler.NewFeedbackHandler(feedbackRepo)
	mapRepo := repository.NewMapCoverageRepository(pool)
	mapBuilder := &mapbuild.Builder{Dir: cfg.MapsDir, SourceURL: cfg.MapSourceURL}
	mapCoverageHandler := handler.NewMapCoverageHandler(mapRepo, mapBuilder, cfg.MapsPublicURL)
	// Builds running when the server stopped can't resume: mark them failed and drop their partial files.
	if files, err := mapRepo.FailInterruptedBuilds(context.Background()); err != nil {
		log.Printf("map builds: %v", err)
	} else {
		for i := range files {
			mapBuilder.Remove(files[i] + ".part")
		}
	}

	pushTokenRepo := repository.NewPushTokenRepository(pool)
	notifier := &push.Notifier{Tokens: pushTokenRepo}
	if cfg.FirebaseCredentials != "" {
		sender, err := push.NewSender(cfg.FirebaseCredentials)
		if err != nil {
			log.Fatalf("push: %v", err)
		}
		notifier.Sender = sender
		log.Print("push notifications: on")
	}
	pushHandler := handler.NewPushHandler(pushTokenRepo, notifier)
	campaignHandler := handler.NewCampaignHandler(repository.NewCampaignRepository(pool))
	myPlaceRepo := repository.NewMyPlaceRepository(pool)
	myPlaceHandler := handler.NewMyPlaceHandler(myPlaceRepo)
	geocodeHandler := handler.NewGeocodeHandler()
	promoNearbyHandler := handler.NewPromoNearbyHandler(repository.NewPromoNearbyRepository(pool), geocodeHandler)
	notifications := handler.NewNotifications(notifier, pushTokenRepo, signalRepo, myPlaceRepo)
	notificationLimitsHandler := handler.NewNotificationLimitsHandler(repository.NewNotificationLimitsRepository(pool), notifications)
	notifications.People = personRepo
	signalHandler.Notify, spotHandler.Notify, personHandler.Notify = notifications, notifications, notifications
	blockRepo := repository.NewBlockRepository(pool)
	blockHandler := handler.NewBlockHandler(blockRepo)
	signalHandler.Blocks, notifications.Blocks = blockRepo, blockRepo
	safetyHandler, err := handler.NewSafety(safetyRepo, personRepo, spotRepo, circleRepo, files)
	if err != nil {
		log.Fatalf("safety: %v", err)
	}
	safetyHandler.Notify, safetyHandler.Mail = notifications, loginCodeHandler.SendMail
	personHandler.Safety, spotHandler.Safety, signalHandler.Safety = safetyHandler, safetyHandler, safetyHandler
	circleHandler.Safety, ratingHandler.Safety, appAuthHandler.Safety = safetyHandler, safetyHandler, safetyHandler

	r := chi.NewRouter()

	// Global middleware
	// Behind the hosting proxy every request comes from the proxy's address; rate limits need the caller's.
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second)) // API-02: per-request timeout
	appCORS := cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})
	// The app and its map WebView are open to any origin, as before. The promo page's own endpoint is not:
	// it gets no CORS headers, so a page on another site can't read its answer.
	r.Use(func(next http.Handler) http.Handler {
		withCORS := appCORS(next)
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if strings.HasPrefix(req.URL.Path, "/promo/") {
				next.ServeHTTP(w, req)
				return
			}
			withCORS.ServeHTTP(w, req)
		})
	})

	// API-01: global rate limit — 100 requests/minute per IP
	r.Use(httprate.LimitByIP(100, time.Minute))

	// Static file serving for uploads and exports
	filesServer := http.StripPrefix("/files/", http.FileServer(http.Dir(cfg.FilesDir)))
	r.Handle("/files/*", filesServer)
	// Our map files. FileServer answers Range requests, which is how the app reads PMTiles.
	// No folder listings and no half-built files.
	mapsServer := http.StripPrefix("/maps/", http.FileServer(http.Dir(cfg.MapsDir)))
	r.Handle("/maps/*", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, ".pmtiles") {
			http.NotFound(w, r)
			return
		}
		mapsServer.ServeHTTP(w, r)
	}))

	// Infrastructure endpoints (no version prefix)
	r.Get("/service-metadata", serviceMetadataHandler(cfg, appTokenRepo, personRepo, mapRepo))
	r.Get("/health", healthHandler(pool))
	// The promo page's "what is around me" button: no login, few results, our own page only, 12 a minute per IP.
	r.With(httprate.LimitByIP(12, time.Minute)).Post("/promo/nearby", promoNearbyHandler.Nearby)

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
			protected.Post("/spots/bulk-delete", spotHandler.BulkDelete)
			protected.Get("/spots/{spotId}", spotHandler.Get)
			protected.With(writeLimit, safetyHandler.RequireConsent).Put("/spots/{spotId}", spotHandler.Update)
			protected.With(writeLimit).Delete("/spots/{spotId}", spotHandler.Delete)
			protected.With(writeLimit).Put("/spots/{spotId}/status", spotHandler.UpdateStatus)
			protected.With(writeLimit).Post("/spots/{spotId}/location", spotHandler.UpdateLocation)
			protected.With(writeLimit, safetyHandler.RequireConsent).Put("/spots/{spotId}/note", spotHandler.SetNote)
			protected.Get("/spots/nearby", spotHandler.FindNearby)
			protected.Get("/spots/{spotId}/signals", signalHandler.FindBySpot)
			protected.Get("/spots/{spotId}/signals/summary", signalHandler.CountBySpot)
			protected.Get("/spots/{spotId}/ratings/summary", ratingHandler.GetSpotSummary)
			protected.With(writeLimit, safetyHandler.RequireConsent).Post("/spots/{spotId}/photo", photoHandler.UploadSpotPhoto)
			protected.Get("/spots/{spotId}/circles", circleHandler.GetCirclesForSpot)

			// Persons
			protected.Get("/persons", personHandler.List)
			protected.Get("/persons/types", personHandler.ListUserTypes)
			protected.With(writeLimit).Post("/persons/types", personHandler.CreateUserType)
			protected.With(writeLimit).Put("/persons/types/{id}", personHandler.UpdateUserType)
			protected.Get("/business/services", personHandler.ListBusinessServices)
			protected.With(writeLimit).Post("/business/services", personHandler.CreateBusinessService)
			protected.With(writeLimit).Put("/business/services/{id}", personHandler.UpdateBusinessService)
			protected.With(writeLimit).Delete("/business/services/{id}", personHandler.DeleteBusinessService)
			protected.Get("/business/users/{userId}/services", personHandler.ListUserServices)
                        protected.Get("/business/users/{userId}/instances", personHandler.ListUserServiceInstances) 
                        protected.With(writeLimit).Post("/business/users/{userId}/instances", personHandler.CreateUserServiceInstance) 
                        protected.With(writeLimit).Put("/business/users/{userId}/instances/{instanceId}", personHandler.UpdateUserServiceInstance) 
                        protected.With(writeLimit).Delete("/business/users/{userId}/instances/{instanceId}", personHandler.DeleteUserServiceInstance) 
			protected.With(writeLimit).Put("/business/users/{userId}/services/{serviceId}", personHandler.UpsertUserService)
			protected.With(writeLimit).Post("/business/users/{userId}/upload", photoHandler.UploadUserFile)
			protected.Get("/persons/lookup", personHandler.Lookup)
			protected.With(registerLimit).Post("/persons/register", personHandler.Register)
			protected.Get("/persons/{personId}", personHandler.Get)
			protected.With(writeLimit).Put("/persons/{personId}", personHandler.Update)
			protected.With(writeLimit).Delete("/persons/{personId}", personHandler.DeleteAccount)
			protected.Get("/persons/{personId}/activities", personHandler.ListActivities)
			protected.Get("/persons/{personId}/activities/history", personHandler.ListActivityHistory)
			protected.With(writeLimit, safetyHandler.RequireConsent).Post("/persons/{personId}/activities", personHandler.CreateActivity)
			protected.With(writeLimit).Post("/persons/{personId}/activities/{spotId}/undrop", personHandler.UndropActivity)
			protected.Get("/persons/{personId}/signals", signalHandler.FindByPerson)
			protected.Get("/persons/{personId}/signals/history", signalHistoryHandler.ListForPerson)
			protected.With(writeLimit).Put("/persons/{personId}/locked", personHandler.SetLocked)
			protected.With(writeLimit).Put("/persons/{personId}/unprotect-phone", personHandler.UnprotectPhone)
			protected.With(writeLimit, safetyHandler.RequireConsent).Post("/persons/{personId}/photo", photoHandler.UploadPersonPhoto)

			// Signals
			protected.Get("/signals", signalHandler.List)
			protected.With(writeLimit, safetyHandler.RequireConsent).Post("/signals", signalHandler.RaiseSignal)
			protected.Post("/signals/history/move", signalHistoryHandler.MoveToHistory)
			protected.Delete("/signals/history/clean", signalHistoryHandler.CleanHistory)
			protected.Get("/signals/history", signalHistoryHandler.List)
			protected.With(writeLimit).Delete("/signals/{signalId}", signalHandler.CancelSignal)
			protected.With(writeLimit, safetyHandler.RequireConsent).Put("/signals/{signalId}/message", signalHandler.SetMessage)

			// Ratings
			protected.With(writeLimit, safetyHandler.RequireConsent).Post("/ratings", ratingHandler.Create)
			protected.Get("/ratings", ratingHandler.List)
			protected.With(writeLimit).Delete("/ratings/{ratingId}", ratingHandler.Delete)

			// Circles
			protected.Get("/circles", circleHandler.ListByOwner)
			protected.With(writeLimit, safetyHandler.RequireConsent).Post("/circles", circleHandler.Create)
			protected.With(writeLimit, safetyHandler.RequireConsent).Put("/circles/{circleId}", circleHandler.Update)
			protected.With(writeLimit).Delete("/circles/{circleId}", circleHandler.Delete)
			protected.With(writeLimit).Post("/circles/join", circleHandler.Join)
			protected.Get("/circles/{circleId}/members", circleHandler.ListMembers)
			protected.With(writeLimit).Post("/circles/{circleId}/members", circleHandler.AddMember)
			protected.With(writeLimit).Delete("/circles/{circleId}/members/{personId}", circleHandler.RemoveMember)
			protected.Get("/persons/{personId}/circles", circleHandler.ListWithMember)

			// Blocks
			protected.Get("/blocks", blockHandler.List)
			protected.With(writeLimit).Post("/blocks", blockHandler.Block)
			protected.With(writeLimit).Delete("/blocks/{personId}", blockHandler.Unblock)

			// Feedback
			protected.With(writeLimit).Post("/consent", safetyHandler.Consent)
			protected.With(writeLimit).Post("/reports", safetyHandler.Report)
			protected.Get("/reports", safetyHandler.List)
			protected.Post("/reports/{id}/resolve", safetyHandler.Resolve)
			protected.Get("/safety/settings", safetyHandler.GetSettings)
			protected.Put("/safety/settings", safetyHandler.SaveSettings)

			protected.Get("/feedback", feedbackHandler.List)
			protected.With(writeLimit).Post("/feedback", feedbackHandler.Create)
			protected.Delete("/feedback/{id}", feedbackHandler.Delete)
			protected.Put("/push/token", pushHandler.SaveToken)
			protected.Delete("/push/token", pushHandler.RemoveToken)
			protected.Get("/push/settings", pushHandler.GetSettings)
			protected.Put("/push/settings", pushHandler.SetSetting)
			protected.Get("/campaigns", campaignHandler.List)
			protected.Get("/notifications/limits", notificationLimitsHandler.Get)
			protected.Put("/notifications/limits", notificationLimitsHandler.Save)
			protected.Get("/login-codes/delivery", loginCodeHandler.Get)
			protected.Put("/login-codes/delivery", loginCodeHandler.Save)
			protected.With(writeLimit).Post("/login-codes/test", loginCodeHandler.Test)
			protected.With(writeLimit).Get("/geocode/reverse", geocodeHandler.Reverse)
			protected.Get("/places", myPlaceHandler.List)
			protected.Post("/places", myPlaceHandler.Save)
			protected.Put("/places/{id}", myPlaceHandler.Rename)
			protected.Delete("/places/{id}", myPlaceHandler.Delete)
			protected.Post("/persons/{personId}/push-test", pushHandler.SendTest)
			protected.With(writeLimit).Post("/map/missing", mapCoverageHandler.ReportMissing)
			protected.Get("/map/missing", mapCoverageHandler.ListMissing)
			protected.Delete("/map/missing/{id}", mapCoverageHandler.DeleteMissing)
			protected.Get("/map/sources", mapCoverageHandler.ListSources)
			protected.Post("/map/sources", mapCoverageHandler.CreateSource)
			protected.Put("/map/sources/{id}", mapCoverageHandler.UpdateSource)
			protected.Delete("/map/sources/{id}", mapCoverageHandler.DeleteSource)
			protected.Get("/map/countries", mapCoverageHandler.ListCountries)
			protected.Get("/map/countries/{code}/cities", mapCoverageHandler.ListCities)
			protected.Post("/map/estimate", mapCoverageHandler.EstimateMap)
			protected.Post("/map/builds", mapCoverageHandler.BuildMap)
		})
	})

	// Hosting: the admin console under its own path, the promo page everywhere else.
	if cfg.ConsoleDir != "" {
		prefix := "/" + cfg.ConsolePath
		r.Get(prefix, http.RedirectHandler(prefix+"/", http.StatusMovedPermanently).ServeHTTP)
		r.Handle(prefix+"/*", http.StripPrefix(prefix, http.FileServer(http.Dir(cfg.ConsoleDir))))
	}
	// A shared spot link: a page that opens the spot in the app.
	r.Get("/s/{spotId}", spotHandler.SpotLink)
	if cfg.PromoDir != "" {
		promoFiles := http.FileServer(http.Dir(cfg.PromoDir))
		r.Handle("/*", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			// The page may talk only to this server, can't be framed, and can't be re-pointed with <base>.
			w.Header().Set("Content-Security-Policy", "connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; object-src 'none'; form-action 'self'")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			w.Header().Set("Permissions-Policy", "geolocation=(self), camera=(), microphone=()")
			promoFiles.ServeHTTP(w, req)
		}))
	}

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
func serviceMetadataHandler(cfg config.Config, appTokenRepo repository.AppTokenRepository, personRepo repository.PersonRepository, mapRepo repository.MapCoverageRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiURL := cfg.APIBaseURL + "/api/v1"
		meta := map[string]any{
			"api_base_url":    apiURL,
			"app_min_version": cfg.AppMinVersion,
			"map_min_zoom":    cfg.MapMinZoom,
			"map_max_zoom":    cfg.MapMaxZoom,
		}
		// The map files we host; the app uses OpenStreetMap where none of them covers the view.
		maps := []map[string]any{}
		if sources, err := mapRepo.ListAppMaps(r.Context()); err != nil {
			log.Printf("service metadata: list maps: %v", err)
		} else {
			for i := range sources {
				m := map[string]any{"name": sources[i].Name, "url": sources[i].URL, "version": sources[i].Version}
				if len(sources[i].Area) > 0 {
					m["area"] = sources[i].Area
				}
				maps = append(maps, m)
			}
		}
		meta["maps"] = maps
		// The build of the app now offered for download (scripts/publish-apk.sh writes it): an older app offers to update.
		if cfg.PromoDir != "" {
			if b, err := os.ReadFile(filepath.Join(cfg.PromoDir, "app-build.txt")); err == nil {
				meta["app_latest_build"] = strings.TrimSpace(string(b))
			}
		}
		if cfg.MapDebug {
			meta["map_debug"] = true
		}

		// Optional: Include user-specific service instances if authenticated
		if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
			token := strings.TrimPrefix(auth, "Bearer ")
			entityType, entityID, err := appTokenRepo.FindByAppToken(r.Context(), token)
			if err == nil && entityType == "person" {
				instances, err := personRepo.ListUserServiceInstances(r.Context(), entityID)
				userServices, _ := personRepo.ListUserServices(r.Context(), entityID)

				// Create a map of system configs by service key
				systemConfigs := make(map[string]any)
				for _, us := range userServices {
					systemConfigs[us.ServiceKey] = us.Config
				}

				if err == nil {
					// Filter for active instances and group by service key
					now := time.Now()
					today := model.Date(now)
					activeInstances := make(map[string]any)
					for _, inst := range instances {
						if inst.Active && (inst.FromDate.IsZero() || !today.Before(inst.FromDate)) && (inst.ToDate.IsZero() || !today.After(inst.ToDate)) {
							// If we have a system config for this service, merge it
							if sys, ok := systemConfigs[inst.ServiceKey]; ok {
								// We assume inst.UserConfig is already a map from the DB scan (JSONB)
								// If not, we'll wrap it.
								merged := make(map[string]any)
								if uMap, ok := inst.UserConfig.(map[string]any); ok {
									for k, v := range uMap {
										merged[k] = v
									}
								}
								merged["system"] = sys
								activeInstances[inst.ServiceKey] = merged
							} else {
								activeInstances[inst.ServiceKey] = inst.UserConfig
							}
						}
					}
					meta["service_instances"] = activeInstances
				}
			}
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

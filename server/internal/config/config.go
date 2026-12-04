package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Env           string
	DatabaseURL   string
	ServerPort    string
	APIBaseURL    string
	AppMinVersion string
	SessionMaxAge time.Duration
	FilesDir      string
	// ConsoleDir holds the built admin console; the server serves it at /ConsolePath/. Empty: not served.
	ConsoleDir string
	// ConsolePath is the address of the console on the server; set a hard-to-guess one in hosting.
	ConsolePath string
	// PromoDir holds the promo page; the server serves it at /. Empty: not served.
	PromoDir string
	// MapsDir holds the map files the server builds and serves at /maps/ (one per country).
	MapsDir string
	// MapsPublicURL is where phones reach MapsDir; default API_BASE_URL + "/maps".
	MapsPublicURL string
	// MapSourceURL pins the Protomaps world build maps are cut from; empty: the newest daily build.
	MapSourceURL string
	// MapMinZoom / MapMaxZoom limit how far the app's map zooms out / in.
	MapMinZoom string
	MapMaxZoom string
	// MapDebug shows the zoom level and map source on the app's map (testing). Empty: hidden.
	MapDebug bool
	// FirebaseCredentials is the Firebase service account key (the JSON file's content). Empty: push is off.
	FirebaseCredentials string
	// LoginCodeInApp: login codes are handed to the app, which fills them in, and no email is sent
	// (LOGIN_CODE_DELIVERY=app). For testing where email can't be sent; it skips the email check.
	LoginCodeInApp bool
	SMTPHost      string
	SMTPPort      string
	SMTPUser      string
	SMTPFrom      string
	SMTPPassword  string
	// PhoneDefaultRegion is the ISO region used to parse phones typed without a country code.
	PhoneDefaultRegion string
}

func Load() Config {
	env := getEnv("APP_ENV", "development")

	// Load .env.{APP_ENV} file if it exists (OS env always wins)
	loadEnvFile(fmt.Sprintf(".env.%s", env))

	port := getEnv("SERVER_PORT", "8080")
	sessionMaxAge := 168 * time.Hour // 7 days default
	if v := os.Getenv("SESSION_MAX_AGE"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			sessionMaxAge = d
		}
	}

	//postgres://outsy:outsy@localhost:5432/outsy?sslmode=disable
	cfg := Config{
		Env:           env,
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://outsy:outsy@localhost:5432/outsy?sslmode=disable"),
		ServerPort:    port,
		APIBaseURL:    getEnv("API_BASE_URL", fmt.Sprintf("http://localhost:%s", port)),
		AppMinVersion: getEnv("APP_MIN_VERSION", "1.0.0"),
		SessionMaxAge: sessionMaxAge,
		FilesDir:      getEnv("FILES_DIR", "./files"),
		ConsoleDir:    os.Getenv("CONSOLE_DIR"),
		ConsolePath:   strings.Trim(getEnv("CONSOLE_PATH", "console"), "/"),
		PromoDir:      os.Getenv("PROMO_DIR"),
		MapsDir:       getEnv("MAPS_DIR", "maps"),
		MapSourceURL:  os.Getenv("MAP_SOURCE_URL"),
		MapDebug:      os.Getenv("MAP_DEBUG") == "true",
		MapMinZoom:    getEnv("MAP_MIN_ZOOM", "11"),
		MapMaxZoom:    getEnv("MAP_MAX_ZOOM", "18"),
		LoginCodeInApp: os.Getenv("LOGIN_CODE_DELIVERY") == "app",
		FirebaseCredentials: os.Getenv("FIREBASE_CREDENTIALS"),
		SMTPHost:      getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:      getEnv("SMTP_PORT", "587"),
		SMTPUser:      os.Getenv("SMTP_USER"),
		SMTPFrom:      getEnv("SMTP_FROM", "outsy.app.service@gmail.com"),
		SMTPPassword:  os.Getenv("SMTP_PASSWORD"),
		PhoneDefaultRegion: getEnv("PHONE_DEFAULT_REGION", "IL"),
	}

	cfg.MapsPublicURL = getEnv("MAPS_PUBLIC_URL", cfg.APIBaseURL+"/maps")

	if env == "production" {
		cfg.validate()
	}

	return cfg
}

func (c Config) Addr() string {
	return fmt.Sprintf(":%s", c.ServerPort)
}

func (c Config) IsProduction() bool {
	return c.Env == "production"
}

// validate checks required config in production mode and fails fast.
func (c Config) validate() {
	if os.Getenv("DATABASE_URL") == "" {
		fatal("DATABASE_URL is required in production")
	}
	if strings.Contains(c.DatabaseURL, "sslmode=disable") {
		fatal("DATABASE_URL must not use sslmode=disable in production")
	}
	if os.Getenv("API_BASE_URL") == "" {
		fatal("API_BASE_URL is required in production")
	}
}

// loadEnvFile reads key=value pairs from a file and sets them as env vars.
// Existing env vars are NOT overridden (OS env always wins).
func loadEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return // file not found is fine
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		// Strip surrounding quotes
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		// Only set if not already in env
		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func fatal(msg string) {
	fmt.Fprintf(os.Stderr, "FATAL [config] %s\n", msg)
	os.Exit(1)
}

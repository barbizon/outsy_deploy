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
	SMTPHost      string
	SMTPPort      string
	SMTPFrom      string
	SMTPPassword  string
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
		DatabaseURL:   getEnv("DATABASE_URL", "postgresql://outsyadmin:B2zyW7Rs1KpLU7fjFRNQ9I00BpgOp59y@dpg-d7ak59ea2pns73afieq0-a/outsydb"),
		ServerPort:    port,
		APIBaseURL:    getEnv("API_BASE_URL", fmt.Sprintf("http://localhost:%s", port)),
		AppMinVersion: getEnv("APP_MIN_VERSION", "1.0.0"),
		SessionMaxAge: sessionMaxAge,
		FilesDir:      getEnv("FILES_DIR", "./files"),
		SMTPHost:      getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:      getEnv("SMTP_PORT", "587"),
		SMTPFrom:      getEnv("SMTP_FROM", "outsy.app.service@gmail.com"),
		SMTPPassword:  os.Getenv("SMTP_PASSWORD"),
	}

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

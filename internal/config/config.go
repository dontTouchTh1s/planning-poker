// Package config loads and validates runtime configuration from the
// environment. Invalid values fail fast at startup.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Defaults used when an environment variable is unset.
const (
	DefaultAddr           = ":8080"
	DefaultDBPath         = "data/planning-poker.db"
	DefaultLogLevel       = "info"
	DefaultMaxRooms       = 10000
	DefaultMaxSubscribers = 64
	DefaultMaxSSEPerIP    = 16
	DefaultRoomTTL        = 12 * time.Hour
)

// Config holds all runtime settings.
type Config struct {
	Addr           string
	DBPath         string
	BaseURL        string
	LogLevel       string
	TrustProxy     bool
	SecureCookies  bool
	MaxRooms       int
	MaxSubscribers int
	MaxSSEPerIP    int
	RoomTTL        time.Duration
	TLSCert        string
	TLSKey         string
	EnablePprof    bool
}

// Load reads configuration from the process environment.
func Load() (Config, error) {
	cfg := Config{
		Addr:           strings.TrimSpace(os.Getenv("PP_ADDR")),
		DBPath:         strings.TrimSpace(os.Getenv("PP_DB_PATH")),
		BaseURL:        strings.TrimSpace(os.Getenv("PP_BASE_URL")),
		LogLevel:       strings.ToLower(strings.TrimSpace(os.Getenv("PP_LOG_LEVEL"))),
		TLSCert:        strings.TrimSpace(os.Getenv("PP_TLS_CERT")),
		TLSKey:         strings.TrimSpace(os.Getenv("PP_TLS_KEY")),
		MaxRooms:       DefaultMaxRooms,
		MaxSubscribers: DefaultMaxSubscribers,
		MaxSSEPerIP:    DefaultMaxSSEPerIP,
		RoomTTL:        DefaultRoomTTL,
	}
	if cfg.Addr == "" {
		if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
			cfg.Addr = ":" + strings.TrimPrefix(port, ":")
		} else {
			cfg.Addr = DefaultAddr
		}
	}
	if cfg.DBPath == "" {
		cfg.DBPath = DefaultDBPath
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = DefaultLogLevel
	}

	var err error
	if cfg.MaxRooms, err = intEnv("PP_MAX_ROOMS", DefaultMaxRooms); err != nil {
		return Config{}, err
	}
	if cfg.MaxSubscribers, err = intEnv("PP_MAX_SUBSCRIBERS", DefaultMaxSubscribers); err != nil {
		return Config{}, err
	}
	if cfg.MaxSSEPerIP, err = intEnv("PP_MAX_SSE_PER_IP", DefaultMaxSSEPerIP); err != nil {
		return Config{}, err
	}
	if cfg.RoomTTL, err = durationEnv("PP_ROOM_TTL", DefaultRoomTTL); err != nil {
		return Config{}, err
	}
	if cfg.TrustProxy, err = boolEnv("PP_TRUST_PROXY"); err != nil {
		return Config{}, err
	}
	if cfg.SecureCookies, err = boolEnv("PP_SECURE_COOKIES"); err != nil {
		return Config{}, err
	}
	if !cfg.SecureCookies && os.Getenv("SECURE_COOKIES") == "1" {
		cfg.SecureCookies = true
	}
	if cfg.EnablePprof, err = boolEnv("PP_ENABLE_PPROF"); err != nil {
		return Config{}, err
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate reports the first invalid setting.
func (c Config) Validate() error {
	if strings.TrimSpace(c.Addr) == "" {
		return errors.New("address must not be empty")
	}
	if strings.TrimSpace(c.DBPath) == "" {
		return errors.New("database path must not be empty")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("log level %q must be debug, info, warn, or error", c.LogLevel)
	}
	if c.MaxRooms < 1 {
		return errors.New("max rooms must be at least 1")
	}
	if c.MaxSubscribers < 1 {
		return errors.New("max subscribers per room must be at least 1")
	}
	if c.MaxSSEPerIP < 1 {
		return errors.New("max SSE streams per IP must be at least 1")
	}
	if c.RoomTTL <= 0 {
		return errors.New("room TTL must be positive")
	}
	if (c.TLSCert == "") != (c.TLSKey == "") {
		return errors.New("TLS certificate and key must be set together")
	}
	if c.BaseURL != "" && !strings.HasPrefix(c.BaseURL, "http://") && !strings.HasPrefix(c.BaseURL, "https://") {
		return errors.New("base URL must start with http:// or https://")
	}
	return nil
}

func intEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return n, nil
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration (e.g. 12h): %w", key, err)
	}
	return d, nil
}

func boolEnv(key string) (bool, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return false, nil
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false: %w", key, err)
	}
	return b, nil
}

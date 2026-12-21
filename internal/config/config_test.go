package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	clear := []string{
		"PP_ADDR", "PP_DB_PATH", "PP_BASE_URL", "PP_LOG_LEVEL", "PPORT", "PORT",
		"PP_TLS_CERT", "PP_TLS_KEY", "PP_MAX_ROOMS", "PP_MAX_SUBSCRIBERS",
		"PP_MAX_SSE_PER_IP", "PP_ROOM_TTL", "PP_TRUST_PROXY", "PP_SECURE_COOKIES",
		"SECURE_COOKIES", "PP_ENABLE_PPROF",
	}
	for _, k := range clear {
		t.Setenv(k, "")
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Addr != DefaultAddr || cfg.DBPath != DefaultDBPath || cfg.LogLevel != DefaultLogLevel {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.RoomTTL != DefaultRoomTTL || cfg.MaxRooms != DefaultMaxRooms {
		t.Fatalf("unexpected limit defaults: %+v", cfg)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("PP_ADDR", "127.0.0.1:9000")
	t.Setenv("PP_DB_PATH", "/tmp/pp.db")
	t.Setenv("PP_LOG_LEVEL", "debug")
	t.Setenv("PP_MAX_ROOMS", "42")
	t.Setenv("PP_ROOM_TTL", "30m")
	t.Setenv("PP_TRUST_PROXY", "true")
	t.Setenv("PP_SECURE_COOKIES", "1")
	t.Setenv("PP_TLS_CERT", "/c")
	t.Setenv("PP_TLS_KEY", "/k")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Addr != "127.0.0.1:9000" || cfg.DBPath != "/tmp/pp.db" || cfg.LogLevel != "debug" {
		t.Fatalf("overrides not applied: %+v", cfg)
	}
	if cfg.MaxRooms != 42 || cfg.RoomTTL != 30*time.Minute || !cfg.TrustProxy || !cfg.SecureCookies {
		t.Fatalf("overrides not applied: %+v", cfg)
	}
}

func TestLoadRejectsInvalid(t *testing.T) {
	t.Setenv("PP_MAX_ROOMS", "0")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for zero max rooms")
	}
	t.Setenv("PP_MAX_ROOMS", "10")
	t.Setenv("PP_LOG_LEVEL", "loud")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid log level")
	}
}

func TestValidateTLSRequiresPair(t *testing.T) {
	cfg := Config{
		Addr: ":8080", DBPath: "x", LogLevel: "info",
		MaxRooms: 1, MaxSubscribers: 1, MaxSSEPerIP: 1, RoomTTL: time.Hour,
		TLSCert: "/cert",
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error when only TLS cert is set")
	}
}

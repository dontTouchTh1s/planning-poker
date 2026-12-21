package main

import (
	"context"
	"crypto/tls"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"planningpoker/internal/adapters/boltstore"
	"planningpoker/internal/adapters/httpapi"
	"planningpoker/internal/adapters/system"
	"planningpoker/internal/app"
	"planningpoker/internal/config"
	"planningpoker/internal/platform"
)

//go:embed web
var webFS embed.FS

// Build metadata is injected with -ldflags at release time.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "healthcheck":
			os.Exit(runHealthcheck())
		case "version":
			fmt.Printf("planning-poker %s (commit %s, built %s)\n", version, commit, date)
			return
		case "backup":
			os.Exit(runBackup(os.Args[2:]))
		}
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}
	logger := newLogger(cfg.LogLevel)
	slog.SetDefault(logger)
	run(cfg, logger)
}

func run(cfg config.Config, logger *slog.Logger) {
	clock := system.Clock{}
	ids := system.IDGenerator{}

	store, err := boltstore.Open(cfg.DBPath, ids)
	if err != nil {
		log.Fatalf("could not open database %q: %v", cfg.DBPath, err)
	}
	svc := app.NewService(clock, ids, store, app.WithLimits(cfg.MaxRooms, cfg.MaxSubscribers, cfg.RoomTTL))
	loaded, err := svc.Load(context.Background())
	if err != nil {
		store.Close()
		log.Fatalf("could not load rooms: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go svc.RunGC(ctx, 10*time.Minute)

	pages, err := fs.Sub(webFS, "web")
	if err != nil {
		store.Close()
		log.Fatal(err)
	}
	staticFS, err := fs.Sub(webFS, "web/static")
	if err != nil {
		store.Close()
		log.Fatal(err)
	}
	api := httpapi.New(svc, pages, staticFS,
		httpapi.WithSecurity(cfg.SecureCookies, cfg.TrustProxy),
		httpapi.WithSSELimit(cfg.MaxSSEPerIP),
		httpapi.WithVersion(version, commit, date),
		httpapi.WithLogger(logger),
		httpapi.WithPprof(cfg.EnablePprof),
	)
	go cleanupLoop(ctx, api)

	useTLS := cfg.TLSCert != ""
	scheme := "http"
	if useTLS {
		scheme = "https"
	}
	port := displayPort(cfg.Addr)
	absDBPath, _ := filepath.Abs(cfg.DBPath)

	fmt.Println()
	fmt.Println("  Planning Poker is running")
	fmt.Printf("  Local:   %s://localhost:%s\n", scheme, port)
	for _, ip := range platform.LocalIPs() {
		fmt.Printf("  Network: %s://%s:%s\n", scheme, ip, port)
	}
	fmt.Printf("  Data:    %s (%d room(s) loaded)\n", absDBPath, loaded)
	fmt.Printf("  Version: %s\n", version)
	if cfg.BaseURL != "" {
		fmt.Printf("  Public:  %s\n", cfg.BaseURL)
	}
	fmt.Println()
	fmt.Println("  Share a room link with people on the same network.")
	fmt.Println()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       20 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 16,
		BaseContext: func(net.Listener) context.Context {
			return ctx
		},
	}

	serveErr := make(chan error, 1)
	go func() {
		if useTLS {
			serveErr <- srv.ListenAndServeTLS(cfg.TLSCert, cfg.TLSKey)
			return
		}
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			_ = store.Close()
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := srv.Shutdown(shutdownCtx)
		cancel()
		if err != nil {
			logger.Warn("graceful shutdown incomplete", "error", err)
		}
		<-serveErr
	}
	if err := store.Close(); err != nil {
		logger.Warn("closing database", "error", err)
	}
}

func newLogger(level string) *slog.Logger {
	lvl := slog.LevelInfo
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
}

func displayPort(addr string) string {
	if _, port, err := net.SplitHostPort(addr); err == nil && port != "" {
		return port
	}
	return strings.TrimPrefix(addr, ":")
}

func runHealthcheck() int {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	scheme := "http"
	if cfg.TLSCert != "" {
		scheme = "https"
	}
	client := &http.Client{Timeout: 2 * time.Second}
	if scheme == "https" {
		client.Transport = &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}} // #nosec G402 - local self-check
	}
	res, err := client.Get(scheme + "://127.0.0.1:" + displayPort(cfg.Addr) + "/healthz")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "healthcheck returned %d\n", res.StatusCode)
		return 1
	}
	return 0
}

func runBackup(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: planning-poker backup <output-file>")
		return 2
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := boltstore.Backup(cfg.DBPath, args[0]); err != nil {
		fmt.Fprintf(os.Stderr, "backup failed: %v\n", err)
		return 1
	}
	fmt.Printf("backup written to %s\n", args[0])
	return 0
}

func cleanupLoop(ctx context.Context, api *httpapi.Server) {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			api.Cleanup()
		}
	}
}

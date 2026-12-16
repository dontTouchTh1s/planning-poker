package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"planningpoker/internal/adapters/boltstore"
	"planningpoker/internal/adapters/httpapi"
	"planningpoker/internal/adapters/system"
	"planningpoker/internal/app"
	"planningpoker/internal/platform"
)

//go:embed web
var webFS embed.FS

const defaultDBPath = "data/planning-poker.db"

func main() {
	dbPath := os.Getenv("PP_DB_PATH")
	if dbPath == "" {
		dbPath = defaultDBPath
	}

	clock := system.Clock{}
	ids := system.IDGenerator{}

	store, err := boltstore.Open(dbPath, ids)
	if err != nil {
		log.Fatalf("could not open database %q: %v", dbPath, err)
	}
	svc := app.NewService(clock, ids, store)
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
	api := httpapi.New(svc, pages, staticFS)
	go cleanupLoop(ctx, api)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	absDBPath, _ := filepath.Abs(dbPath)

	fmt.Println()
	fmt.Println("  Planning Poker is running")
	fmt.Printf("  Local:   http://localhost:%s\n", port)
	for _, ip := range platform.LocalIPs() {
		fmt.Printf("  Network: http://%s:%s\n", ip, port)
	}
	fmt.Printf("  Data:    %s (%d room(s) loaded)\n", absDBPath, loaded)
	fmt.Println()
	fmt.Println("  Share a room link with people on the same network.")
	fmt.Println()

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       20 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		store.Close()
		log.Fatalf("server error: %v", err)
	}
	if err := store.Close(); err != nil {
		log.Printf("closing database: %v", err)
	}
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

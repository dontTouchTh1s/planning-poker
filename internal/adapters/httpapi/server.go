// Package httpapi is the driving adapter that exposes the application over
// HTTP and server-sent events.
package httpapi

import (
	"io/fs"
	"net/http"
	"time"

	"planningpoker/internal/app"
)

const (
	cookieName   = "pp_session"
	sessionTTL   = 12 * time.Hour
	maxBodyBytes = 32 << 10
)

// Server adapts HTTP requests to application use cases.
type Server struct {
	svc     *app.Service
	pages   fs.FS
	static  fs.FS
	limiter *rateLimiter
}

// New builds the HTTP adapter. pages is rooted at the web directory and
// staticFS at web/static.
func New(svc *app.Service, pages, staticFS fs.FS) *Server {
	return &Server{
		svc:     svc,
		pages:   pages,
		static:  staticFS,
		limiter: newRateLimiter(20, 60),
	}
}

// Cleanup evicts stale rate-limiter buckets.
func (s *Server) Cleanup() {
	s.limiter.cleanup(15 * time.Minute)
}

// Handler wires the routes and wraps them with the security and API guards.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /{id}", s.handleRoomPage)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/static/favicon.svg", http.StatusMovedPermanently)
	})
	mux.Handle("GET /static/", staticHandler(s.static))

	mux.HandleFunc("POST /api/rooms", s.handleCreate)
	mux.HandleFunc("GET /api/network", s.handleNetwork)
	mux.HandleFunc("GET /api/rooms/{id}", s.handleState)
	mux.HandleFunc("GET /api/rooms/{id}/events", s.handleEvents)
	mux.HandleFunc("POST /api/rooms/{id}/join", s.handleJoin)
	mux.HandleFunc("POST /api/rooms/{id}/vote", s.handleVote)
	mux.HandleFunc("POST /api/rooms/{id}/reveal", s.handleReveal)
	mux.HandleFunc("POST /api/rooms/{id}/reset", s.handleReset)
	mux.HandleFunc("POST /api/rooms/{id}/topic", s.handleTopic)
	mux.HandleFunc("POST /api/rooms/{id}/rename", s.handleRename)
	mux.HandleFunc("POST /api/rooms/{id}/participant", s.handleParticipant)

	return securityHeaders(s.apiGuard(mux))
}

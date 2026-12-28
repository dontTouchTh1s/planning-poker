// Package httpapi is the driving adapter that exposes the application over
// HTTP and server-sent events.
package httpapi

import (
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/pprof"
	"time"

	"planningpoker/internal/app"
)

const (
	cookieName         = "pp_session"
	csrfCookieName     = "pp_csrf"
	sessionTTL         = 12 * time.Hour
	maxBodyBytes       = 32 << 10
	defaultMaxSSEPerIP = 16
)

// Server adapts HTTP requests to application use cases.
type Server struct {
	svc        *app.Service
	pages      fs.FS
	static     fs.FS
	assets     *assetVersions
	limiter    *rateLimiter
	sseLimiter *connLimiter

	secureCookies bool
	trustProxy    bool
	enablePprof   bool

	version string
	commit  string
	date    string

	logger  *slog.Logger
	metrics *metrics
}

// Option customizes the HTTP adapter.
type Option func(*Server)

// WithSecurity configures cookie security and reverse-proxy trust.
func WithSecurity(secureCookies, trustProxy bool) Option {
	return func(s *Server) {
		s.secureCookies = secureCookies
		s.trustProxy = trustProxy
	}
}

// WithSSELimit caps concurrent SSE streams per client IP.
func WithSSELimit(max int) Option {
	return func(s *Server) {
		if max > 0 {
			s.sseLimiter = newConnLimiter(max)
		}
	}
}

// WithVersion reports build metadata from /version and /metrics.
func WithVersion(version, commit, date string) Option {
	return func(s *Server) {
		if version != "" {
			s.version = version
		}
		if commit != "" {
			s.commit = commit
		}
		if date != "" {
			s.date = date
		}
	}
}

// WithLogger sets the structured logger used by the request middleware.
func WithLogger(logger *slog.Logger) Option {
	return func(s *Server) {
		if logger != nil {
			s.logger = logger
		}
	}
}

// WithPprof exposes the standard Go profiling endpoints under /debug/pprof/.
func WithPprof(enabled bool) Option {
	return func(s *Server) { s.enablePprof = enabled }
}

// New builds the HTTP adapter. pages is rooted at the web directory and
// staticFS at web/static.
func New(svc *app.Service, pages, staticFS fs.FS, opts ...Option) *Server {
	s := &Server{
		svc:        svc,
		pages:      pages,
		static:     staticFS,
		assets:     buildAssetVersions(staticFS),
		limiter:    newRateLimiter(10, 30),
		sseLimiter: newConnLimiter(defaultMaxSSEPerIP),
		version:    "dev",
		commit:     "none",
		date:       "unknown",
		logger:     slog.Default(),
		metrics:    newMetrics(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// Cleanup evicts stale rate-limiter buckets.
func (s *Server) Cleanup() {
	s.limiter.cleanup(15 * time.Minute)
}

// Handler wires the routes and wraps them with the security and API guards.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)
	mux.HandleFunc("GET /version", s.handleVersion)
	mux.HandleFunc("GET /metrics", s.handleMetrics)
	mux.HandleFunc("GET /robots.txt", s.handleRobots)
	mux.HandleFunc("GET /{id}", s.handleRoomPage)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/static/favicon.svg", http.StatusMovedPermanently)
	})
	mux.Handle("GET /static/", staticHandler(s.static, s.assets))
	mux.HandleFunc("GET /sw.js", s.handleServiceWorker)
	mux.HandleFunc("GET /manifest.webmanifest", s.handleManifest)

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
	mux.HandleFunc("POST /api/rooms/{id}/leave", s.handleLeave)
	mux.HandleFunc("POST /api/rooms/{id}/kick", s.handleKick)
	mux.HandleFunc("POST /api/rooms/{id}/transfer", s.handleTransfer)
	mux.HandleFunc("POST /api/rooms/{id}/reclaim", s.handleReclaim)
	mux.HandleFunc("POST /api/rooms/{id}/lock", s.handleLock)
	mux.HandleFunc("POST /api/rooms/{id}/passcode", s.handlePasscode)
	mux.HandleFunc("POST /api/rooms/{id}/delete", s.handleDelete)
	mux.HandleFunc("POST /api/rooms/{id}/extend", s.handleExtend)
	mux.HandleFunc("POST /api/rooms/{id}/queue", s.handleQueue)
	mux.HandleFunc("POST /api/rooms/{id}/topic/next", s.handleNextTopic)
	mux.HandleFunc("POST /api/rooms/{id}/timer", s.handleTimer)
	mux.HandleFunc("GET /api/rooms/{id}/history", s.handleHistory)
	mux.HandleFunc("GET /api/rooms/{id}/qr", s.handleRoomQR)

	if s.enablePprof {
		mux.HandleFunc("GET /debug/pprof/", pprof.Index)
		mux.HandleFunc("GET /debug/pprof/cmdline", pprof.Cmdline)
		mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)
		mux.HandleFunc("GET /debug/pprof/symbol", pprof.Symbol)
		mux.HandleFunc("GET /debug/pprof/trace", pprof.Trace)
	}

	return s.securityHeaders(s.withRequestLogging(s.withRecovery(s.apiGuard(mux))))
}

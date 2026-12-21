package httpapi

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

type metrics struct {
	requests      atomic.Uint64
	errors        atomic.Uint64
	durationNanos atomic.Uint64
	sseConns      atomic.Int64
	sseEvents     atomic.Uint64
}

func newMetrics() *metrics { return &metrics{} }

func (m *metrics) observe(status int, d time.Duration) {
	m.requests.Add(1)
	if status >= 500 {
		m.errors.Add(1)
	}
	if d > 0 {
		m.durationNanos.Add(uint64(d))
	}
}

func (m *metrics) addSSE(delta int64) { m.sseConns.Add(delta) }
func (m *metrics) incSSEEvent()       { m.sseEvents.Add(1) }

func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"version": s.version,
		"commit":  s.commit,
		"date":    s.date,
	})
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	svc := s.svc.Metrics()
	requests := s.metrics.requests.Load()
	duration := float64(s.metrics.durationNanos.Load()) / float64(time.Second)

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	fmt.Fprintln(w, "# HELP pp_rooms_loaded Rooms currently held in memory.")
	fmt.Fprintln(w, "# TYPE pp_rooms_loaded gauge")
	fmt.Fprintf(w, "pp_rooms_loaded %d\n", svc.Rooms)

	fmt.Fprintln(w, "# HELP pp_room_subscribers Active SSE subscribers across all rooms.")
	fmt.Fprintln(w, "# TYPE pp_room_subscribers gauge")
	fmt.Fprintf(w, "pp_room_subscribers %d\n", svc.Subscribers)

	fmt.Fprintln(w, "# HELP pp_votes_total Votes accepted since start.")
	fmt.Fprintln(w, "# TYPE pp_votes_total counter")
	fmt.Fprintf(w, "pp_votes_total %d\n", svc.Votes)

	fmt.Fprintln(w, "# HELP pp_reveals_total Reveals performed since start.")
	fmt.Fprintln(w, "# TYPE pp_reveals_total counter")
	fmt.Fprintf(w, "pp_reveals_total %d\n", svc.Reveals)

	fmt.Fprintln(w, "# HELP pp_gc_runs_total Idle-room collection runs since start.")
	fmt.Fprintln(w, "# TYPE pp_gc_runs_total counter")
	fmt.Fprintf(w, "pp_gc_runs_total %d\n", svc.GCRuns)

	fmt.Fprintln(w, "# HELP pp_gc_evictions_total Rooms evicted by the collector.")
	fmt.Fprintln(w, "# TYPE pp_gc_evictions_total counter")
	fmt.Fprintf(w, "pp_gc_evictions_total %d\n", svc.GCEvictions)

	fmt.Fprintln(w, "# HELP pp_http_requests_total HTTP requests served.")
	fmt.Fprintln(w, "# TYPE pp_http_requests_total counter")
	fmt.Fprintf(w, "pp_http_requests_total %d\n", requests)

	fmt.Fprintln(w, "# HELP pp_http_errors_total HTTP 5xx responses served.")
	fmt.Fprintln(w, "# TYPE pp_http_errors_total counter")
	fmt.Fprintf(w, "pp_http_errors_total %d\n", s.metrics.errors.Load())

	fmt.Fprintln(w, "# HELP pp_http_request_duration_seconds_sum Total time spent serving requests.")
	fmt.Fprintln(w, "# TYPE pp_http_request_duration_seconds_sum counter")
	fmt.Fprintf(w, "pp_http_request_duration_seconds_sum %g\n", duration)

	fmt.Fprintln(w, "# HELP pp_http_request_duration_seconds_count Number of timed requests.")
	fmt.Fprintln(w, "# TYPE pp_http_request_duration_seconds_count counter")
	fmt.Fprintf(w, "pp_http_request_duration_seconds_count %d\n", requests)

	fmt.Fprintln(w, "# HELP pp_sse_connections Currently open SSE streams.")
	fmt.Fprintln(w, "# TYPE pp_sse_connections gauge")
	fmt.Fprintf(w, "pp_sse_connections %d\n", s.metrics.sseConns.Load())

	fmt.Fprintln(w, "# HELP pp_sse_events_total SSE events written.")
	fmt.Fprintln(w, "# TYPE pp_sse_events_total counter")
	fmt.Fprintf(w, "pp_sse_events_total %d\n", s.metrics.sseEvents.Load())
}

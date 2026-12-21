package httpapi_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"planningpoker/internal/adapters/httpapi"
	"planningpoker/internal/adapters/system"
	"planningpoker/internal/app"
	"planningpoker/internal/domain"
	"planningpoker/internal/platform"
)

type fakeRepo struct {
	mu    sync.Mutex
	rooms map[string]*domain.Room
}

func newFakeRepo() *fakeRepo { return &fakeRepo{rooms: map[string]*domain.Room{}} }

func (r *fakeRepo) Save(_ context.Context, room *domain.Room) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rooms[room.ID] = room
	return nil
}

func (r *fakeRepo) Delete(_ context.Context, ids []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range ids {
		delete(r.rooms, id)
	}
	return nil
}

func (r *fakeRepo) Load(_ context.Context, _ time.Time) ([]*domain.Room, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rooms := make([]*domain.Room, 0, len(r.rooms))
	for _, room := range r.rooms {
		rooms = append(rooms, room)
	}
	return rooms, nil
}

func (r *fakeRepo) Ping(_ context.Context) error { return nil }
func (r *fakeRepo) Close() error                 { return nil }

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	svc := app.NewService(system.Clock{}, system.IDGenerator{}, newFakeRepo())
	if _, err := svc.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	pages := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<!doctype html><title>index</title>")},
		"room.html":  &fstest.MapFile{Data: []byte("<!doctype html><title>room</title>")},
	}
	static := fstest.MapFS{
		"style.css":            &fstest.MapFile{Data: []byte("body{}")},
		"sw.js":                &fstest.MapFile{Data: []byte("self.addEventListener('fetch', function () {});")},
		"manifest.webmanifest": &fstest.MapFile{Data: []byte(`{"name":"Planning Poker","start_url":"/"}`)},
	}
	ts := httptest.NewServer(httpapi.New(svc, pages, static).Handler())
	t.Cleanup(ts.Close)
	return ts
}

func newClient(t *testing.T, ts *httptest.Server) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar: %v", err)
	}
	u, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatalf("parse server url: %v", err)
	}
	jar.SetCookies(u, []*http.Cookie{{
		Name:  "pp_csrf",
		Value: platform.NewSessionToken(),
		Path:  "/",
	}})
	return &http.Client{Jar: jar}
}

func csrfFor(c *http.Client, rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	for _, ck := range c.Jar.Cookies(u) {
		if ck.Name == "pp_csrf" {
			return ck.Value
		}
	}
	return ""
}

func doJSON(t *testing.T, c *http.Client, method, url string, body any) (*http.Response, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		reader = strings.NewReader(string(raw))
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
		if token := csrfFor(c, url); token != "" {
			req.Header.Set("X-CSRF-Token", token)
		}
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer res.Body.Close()
	payload := map[string]any{}
	_ = json.NewDecoder(res.Body).Decode(&payload)
	return res, payload
}

func createRoom(t *testing.T, ts *httptest.Server, c *http.Client, name string) string {
	t.Helper()
	res, payload := doJSON(t, c, http.MethodPost, ts.URL+"/api/rooms", map[string]string{
		"name": name, "roomName": "Sprint", "topic": "CTA", "deck": "fibonacci",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("create room status = %d, body = %v", res.StatusCode, payload)
	}
	id, _ := payload["id"].(string)
	if id == "" {
		t.Fatalf("create room returned no id: %v", payload)
	}
	return id
}

func TestHealthReadyRobotsAndNotFound(t *testing.T) {
	ts := newTestServer(t)
	c := newClient(t, ts)

	res, payload := doJSON(t, c, http.MethodGet, ts.URL+"/healthz", nil)
	if res.StatusCode != http.StatusOK || payload["status"] != "ok" {
		t.Fatalf("/healthz = %d %v", res.StatusCode, payload)
	}
	if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("/healthz content-type = %q", ct)
	}

	res, payload = doJSON(t, c, http.MethodGet, ts.URL+"/readyz", nil)
	if res.StatusCode != http.StatusOK || payload["status"] != "ready" {
		t.Fatalf("/readyz = %d %v", res.StatusCode, payload)
	}

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/robots.txt", nil)
	robots, err := c.Do(req)
	if err != nil {
		t.Fatalf("robots: %v", err)
	}
	robots.Body.Close()
	if robots.StatusCode != http.StatusOK {
		t.Fatalf("/robots.txt = %d", robots.StatusCode)
	}

	res, _ = doJSON(t, c, http.MethodGet, ts.URL+"/definitely-missing", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown path = %d, want 404", res.StatusCode)
	}

	res, _ = doJSON(t, c, http.MethodGet, ts.URL+"/abcdefghijkmnopq", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown room page = %d, want 404", res.StatusCode)
	}
}

func TestRoomFlow(t *testing.T) {
	ts := newTestServer(t)
	ana := newClient(t, ts)
	ben := newClient(t, ts)
	id := createRoom(t, ts, ana, "Ana")
	base := ts.URL + "/api/rooms/" + id

	// Valid room page renders with 200.
	page, err := ana.Get(ts.URL + "/" + id)
	if err != nil {
		t.Fatalf("room page: %v", err)
	}
	page.Body.Close()
	if page.StatusCode != http.StatusOK {
		t.Fatalf("room page = %d", page.StatusCode)
	}

	res, payload := doJSON(t, ana, http.MethodGet, base, nil)
	if res.StatusCode != http.StatusOK || payload["isModerator"] != true {
		t.Fatalf("state = %d %v", res.StatusCode, payload)
	}

	res, _ = doJSON(t, ben, http.MethodPost, base+"/join", map[string]string{"name": "Ben", "role": "voter"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("join = %d", res.StatusCode)
	}
	if res, p := doJSON(t, ben, http.MethodPost, base+"/vote", map[string]string{"value": "5"}); res.StatusCode != http.StatusOK {
		t.Fatalf("ben vote = %d %v", res.StatusCode, p)
	}
	if res, p := doJSON(t, ana, http.MethodPost, base+"/vote", map[string]string{"value": "8"}); res.StatusCode != http.StatusOK {
		t.Fatalf("ana vote = %d %v", res.StatusCode, p)
	}

	// Votes stay hidden for others until reveal, but the viewer sees their own.
	res, view := doJSON(t, ben, http.MethodGet, base, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("state = %d", res.StatusCode)
	}
	participants := view["participants"].([]any)
	for _, raw := range participants {
		p := raw.(map[string]any)
		if p["name"] == "Ben" && p["vote"] != "5" {
			t.Fatalf("own vote hidden: %v", p)
		}
		if p["name"] == "Ana" && p["vote"] != "" {
			t.Fatalf("other vote leaked: %v", p)
		}
	}

	if res, _ := doJSON(t, ben, http.MethodPost, base+"/reveal", map[string]any{}); res.StatusCode != http.StatusForbidden {
		t.Fatalf("non-moderator reveal = %d, want 403", res.StatusCode)
	}
	if res, p := doJSON(t, ana, http.MethodPost, base+"/reveal", map[string]any{}); res.StatusCode != http.StatusOK {
		t.Fatalf("reveal = %d %v", res.StatusCode, p)
	}
	res, view = doJSON(t, ana, http.MethodGet, base, nil)
	stats, _ := view["stats"].(map[string]any)
	if view["revealed"] != true || stats["average"] != 6.5 {
		t.Fatalf("revealed state = %v", view)
	}

	if res, _ := doJSON(t, ana, http.MethodPost, base+"/reset", map[string]any{}); res.StatusCode != http.StatusOK {
		t.Fatalf("reset = %d", res.StatusCode)
	}
	if res, p := doJSON(t, ana, http.MethodPost, base+"/topic", map[string]string{"topic": "Next", "deck": "tshirt"}); res.StatusCode != http.StatusOK {
		t.Fatalf("topic = %d %v", res.StatusCode, p)
	}
	if res, _ := doJSON(t, ana, http.MethodPost, base+"/rename", map[string]string{"name": "Renamed"}); res.StatusCode != http.StatusOK {
		t.Fatalf("rename = %d", res.StatusCode)
	}
	res, view = doJSON(t, ana, http.MethodGet, base, nil)
	if view["name"] != "Renamed" || view["deck"] != "tshirt" {
		t.Fatalf("updated state = %v", view)
	}

	// Facilitator adjusts a participant's weight.
	var benID string
	for _, raw := range view["participants"].([]any) {
		p := raw.(map[string]any)
		if p["name"] == "Ben" {
			benID, _ = p["id"].(string)
		}
	}
	if benID == "" {
		t.Fatal("Ben not found")
	}
	res, p := doJSON(t, ana, http.MethodPost, base+"/participant", map[string]any{
		"participantId": benID, "weight": 3.0,
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("participant update = %d %v", res.StatusCode, p)
	}
}

func TestRevealWithoutVotes(t *testing.T) {
	ts := newTestServer(t)
	ana := newClient(t, ts)
	id := createRoom(t, ts, ana, "Ana")
	res, payload := doJSON(t, ana, http.MethodPost, ts.URL+"/api/rooms/"+id+"/reveal", map[string]any{})
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("reveal without votes = %d %v, want 400", res.StatusCode, payload)
	}
}

func TestRequestGuards(t *testing.T) {
	ts := newTestServer(t)
	c := newClient(t, ts)

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/rooms", strings.NewReader(`{"name":"Ana"}`))
	res, err := c.Do(req)
	if err != nil {
		t.Fatalf("no content type: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("missing content type = %d, want 415", res.StatusCode)
	}

	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/rooms", strings.NewReader(`{"name":"Ana"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://evil.example")
	res, err = c.Do(req)
	if err != nil {
		t.Fatalf("cross origin: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin = %d, want 403", res.StatusCode)
	}

	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/rooms", strings.NewReader(`{"unknown":true}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", csrfFor(c, ts.URL+"/api/rooms"))
	res, err = c.Do(req)
	if err != nil {
		t.Fatalf("unknown field: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("unknown field = %d, want 400", res.StatusCode)
	}
	if csp := res.Header.Get("Content-Security-Policy"); csp == "" {
		t.Fatal("missing Content-Security-Policy header")
	}

	// Valid content type and same-origin, but mismatched CSRF header.
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/rooms", strings.NewReader(`{"name":"Ana"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", platform.NewSessionToken())
	res, err = c.Do(req)
	if err != nil {
		t.Fatalf("bad csrf: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("bad csrf = %d, want 403", res.StatusCode)
	}

	// Valid content type and same-origin, but no CSRF header.
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/rooms", strings.NewReader(`{"name":"Ana"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err = c.Do(req)
	if err != nil {
		t.Fatalf("missing csrf: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("missing csrf = %d, want 403", res.StatusCode)
	}
}

func TestHTMLPageIssuesCSRFToken(t *testing.T) {
	ts := newTestServer(t)
	res, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET / = %d", res.StatusCode)
	}
	found := false
	for _, ck := range res.Cookies() {
		if ck.Name == "pp_csrf" && platform.ValidToken(ck.Value) {
			found = true
		}
	}
	if !found {
		t.Fatalf("pp_csrf cookie not issued: %v", res.Cookies())
	}
}

func TestVersionAndMetrics(t *testing.T) {
	ts := newTestServer(t)
	c := newClient(t, ts)

	res, payload := doJSON(t, c, http.MethodGet, ts.URL+"/version", nil)
	if res.StatusCode != http.StatusOK || payload["version"] == "" {
		t.Fatalf("/version = %d %v", res.StatusCode, payload)
	}
	res, _ = doJSON(t, c, http.MethodGet, ts.URL+"/metrics", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("/metrics = %d", res.StatusCode)
	}
}

func readSSE(t *testing.T, sc *bufio.Scanner) (uint64, string) {
	t.Helper()
	var seq uint64
	var data string
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			if data != "" {
				return seq, data
			}
			continue
		}
		if strings.HasPrefix(line, "id: ") {
			parsed, err := strconv.ParseUint(strings.TrimPrefix(line, "id: "), 10, 64)
			if err != nil {
				t.Fatalf("bad event id %q: %v", line, err)
			}
			seq = parsed
		}
		if strings.HasPrefix(line, "data: ") {
			data = strings.TrimPrefix(line, "data: ")
		}
	}
	t.Fatal("SSE stream ended unexpectedly")
	return 0, ""
}

func TestSSEStreamsSequenceIDs(t *testing.T) {
	ts := newTestServer(t)
	c := newClient(t, ts)
	id := createRoom(t, ts, c, "Ana")
	base := ts.URL + "/api/rooms/" + id

	streamCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, _ := http.NewRequestWithContext(streamCtx, http.MethodGet, base+"/events", nil)
	res, err := c.Do(req)
	if err != nil {
		t.Fatalf("events request: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("events status = %d", res.StatusCode)
	}
	sc := bufio.NewScanner(res.Body)
	seq, _ := readSSE(t, sc)
	if seq != 0 {
		t.Fatalf("initial event id = %d, want 0", seq)
	}

	if r, p := doJSON(t, c, http.MethodPost, base+"/vote", map[string]string{"value": "5"}); r.StatusCode != http.StatusOK {
		t.Fatalf("vote = %d %v", r.StatusCode, p)
	}
	seq, data := readSSE(t, sc)
	if seq != 1 {
		t.Fatalf("vote event id = %d, want 1", seq)
	}
	if !strings.Contains(data, `"votedCount":1`) {
		t.Fatalf("vote event payload = %s", data)
	}
}

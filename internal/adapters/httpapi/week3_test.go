package httpapi_test

import (
	"encoding/csv"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func selfParticipantID(t *testing.T, c *http.Client, ts *httptest.Server, roomID string) string {
	t.Helper()
	res, state := doJSON(t, c, http.MethodGet, ts.URL+"/api/rooms/"+roomID, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("state status = %d: %v", res.StatusCode, state)
	}
	participants, _ := state["participants"].([]any)
	for _, raw := range participants {
		p, _ := raw.(map[string]any)
		if isSelf, _ := p["isSelf"].(bool); isSelf {
			id, _ := p["id"].(string)
			if id == "" {
				t.Fatalf("self participant has no id: %v", p)
			}
			return id
		}
	}
	t.Fatalf("self participant not found: %v", state["participants"])
	return ""
}

func TestRoomLifecycleAPI(t *testing.T) {
	ts := newTestServer(t)
	ana := newClient(t, ts)
	res, payload := doJSON(t, ana, http.MethodPost, ts.URL+"/api/rooms", map[string]string{
		"name": "Ana", "roomName": "Sprint", "topic": "CTA", "deck": "fibonacci", "passcode": "secret",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("create status = %d: %v", res.StatusCode, payload)
	}
	id, _ := payload["id"].(string)
	recovery, _ := payload["recoveryCode"].(string)
	if id == "" || recovery == "" {
		t.Fatalf("create response missing fields: %v", payload)
	}
	roomURL := ts.URL + "/api/rooms/" + id

	ben := newClient(t, ts)
	res, _ = doJSON(t, ben, http.MethodPost, roomURL+"/join", map[string]string{"name": "Ben", "role": "voter"})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("join without passcode = %d, want 403", res.StatusCode)
	}
	res, _ = doJSON(t, ben, http.MethodPost, roomURL+"/join", map[string]string{"name": "Ben", "role": "voter", "passcode": "wrong"})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("join with wrong passcode = %d, want 403", res.StatusCode)
	}
	res, _ = doJSON(t, ben, http.MethodPost, roomURL+"/join", map[string]string{"name": "Ben", "role": "voter", "passcode": "secret"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("join with passcode = %d", res.StatusCode)
	}
	benID := selfParticipantID(t, ben, ts, id)

	res, state := doJSON(t, ana, http.MethodGet, roomURL, nil)
	if res.StatusCode != http.StatusOK || state["passcodeRequired"] != true {
		t.Fatalf("state passcodeRequired = %v (status %d)", state["passcodeRequired"], res.StatusCode)
	}

	res, _ = doJSON(t, ana, http.MethodPost, roomURL+"/lock", map[string]bool{"locked": true})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("lock status = %d", res.StatusCode)
	}
	cat := newClient(t, ts)
	res, _ = doJSON(t, cat, http.MethodPost, roomURL+"/join", map[string]string{"name": "Cat", "role": "voter", "passcode": "secret"})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("join locked room = %d, want 409", res.StatusCode)
	}
	res, _ = doJSON(t, ana, http.MethodPost, roomURL+"/lock", map[string]bool{"locked": false})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("unlock status = %d", res.StatusCode)
	}
	res, _ = doJSON(t, cat, http.MethodPost, roomURL+"/join", map[string]string{"name": "Cat", "role": "voter", "passcode": "secret"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("join after unlock = %d", res.StatusCode)
	}

	res, _ = doJSON(t, ana, http.MethodPost, roomURL+"/transfer", map[string]string{"participantId": benID})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("transfer status = %d", res.StatusCode)
	}
	_, state = doJSON(t, ben, http.MethodGet, roomURL, nil)
	if state["isModerator"] != true {
		t.Fatalf("Ben is not moderator after transfer: %v", state["isModerator"])
	}
	res, _ = doJSON(t, ana, http.MethodPost, roomURL+"/reclaim", map[string]string{"code": recovery})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("reclaim status = %d", res.StatusCode)
	}
	_, state = doJSON(t, ana, http.MethodGet, roomURL, nil)
	if state["isModerator"] != true {
		t.Fatal("Ana did not reclaim facilitator")
	}

	res, _ = doJSON(t, ana, http.MethodPost, roomURL+"/kick", map[string]string{"participantId": benID})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("kick status = %d", res.StatusCode)
	}
	res, _ = doJSON(t, cat, http.MethodPost, roomURL+"/delete", map[string]bool{})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("non-moderator delete = %d, want 403", res.StatusCode)
	}

	req, err := http.NewRequest(http.MethodPost, roomURL+"/timer", strings.NewReader(`{"seconds":60}`))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := ana.Do(req)
	if err != nil {
		t.Fatalf("request without csrf: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("request without csrf = %d, want 403", resp.StatusCode)
	}
	res, _ = doJSON(t, ana, http.MethodPost, roomURL+"/delete", map[string]bool{})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("delete status = %d", res.StatusCode)
	}
	res, _ = doJSON(t, ana, http.MethodGet, roomURL, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("state after delete = %d, want 404", res.StatusCode)
	}
}

func TestTopicQueueTimerAndHistoryExportAPI(t *testing.T) {
	ts := newTestServer(t)
	ana := newClient(t, ts)
	res, payload := doJSON(t, ana, http.MethodPost, ts.URL+"/api/rooms", map[string]string{
		"name": "Ana", "roomName": "Sprint", "topic": "=SUM(1)", "deck": "fibonacci",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("create status = %d: %v", res.StatusCode, payload)
	}
	id, _ := payload["id"].(string)
	roomURL := ts.URL + "/api/rooms/" + id
	ben := newClient(t, ts)
	res, _ = doJSON(t, ben, http.MethodPost, roomURL+"/join", map[string]string{"name": "Ben", "role": "voter"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("join status = %d", res.StatusCode)
	}

	voteAndReveal := func(anaVote, benVote string) {
		t.Helper()
		res, _ := doJSON(t, ana, http.MethodPost, roomURL+"/vote", map[string]string{"value": anaVote})
		if res.StatusCode != http.StatusOK {
			t.Fatalf("ana vote %s status = %d", anaVote, res.StatusCode)
		}
		res, _ = doJSON(t, ben, http.MethodPost, roomURL+"/vote", map[string]string{"value": benVote})
		if res.StatusCode != http.StatusOK {
			t.Fatalf("ben vote %s status = %d", benVote, res.StatusCode)
		}
		res, _ = doJSON(t, ana, http.MethodPost, roomURL+"/reveal", map[string]bool{})
		if res.StatusCode != http.StatusOK {
			t.Fatalf("reveal status = %d", res.StatusCode)
		}
	}

	voteAndReveal("5", "8")
	res, _ = doJSON(t, ana, http.MethodPost, roomURL+"/queue", map[string]any{"topics": []string{"Next topic", "Third", " "}})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("queue status = %d", res.StatusCode)
	}
	res, _ = doJSON(t, ana, http.MethodPost, roomURL+"/topic/next", map[string]bool{})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("next topic status = %d", res.StatusCode)
	}
	_, state := doJSON(t, ana, http.MethodGet, roomURL, nil)
	if state["topic"] != "Next topic" {
		t.Fatalf("topic = %v, want Next topic", state["topic"])
	}
	queue, _ := state["queue"].([]any)
	if len(queue) != 1 || queue[0] != "Third" {
		t.Fatalf("queue = %v", queue)
	}
	history, _ := state["history"].([]any)
	if len(history) != 1 {
		t.Fatalf("history len = %d, want 1", len(history))
	}

	voteAndReveal("3", "5")
	res, _ = doJSON(t, ana, http.MethodPost, roomURL+"/timer", map[string]int{"seconds": 60})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("timer status = %d", res.StatusCode)
	}
	_, state = doJSON(t, ana, http.MethodGet, roomURL, nil)
	if ends, _ := state["timerEndsAt"].(string); ends == "" {
		t.Fatalf("timerEndsAt missing: %v", state["timerEndsAt"])
	}
	res, _ = doJSON(t, ana, http.MethodPost, roomURL+"/timer", map[string]int{"seconds": 0})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("clear timer status = %d", res.StatusCode)
	}
	_, state = doJSON(t, ana, http.MethodGet, roomURL, nil)
	if _, present := state["timerEndsAt"]; present {
		t.Fatalf("timerEndsAt still present after clear: %v", state["timerEndsAt"])
	}
	res, _ = doJSON(t, ana, http.MethodPost, roomURL+"/topic", map[string]string{"topic": "Manual", "deck": "tshirt"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("set topic status = %d", res.StatusCode)
	}

	res, export := doJSON(t, ana, http.MethodGet, roomURL+"/history", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("history json status = %d", res.StatusCode)
	}
	history, _ = export["history"].([]any)
	if len(history) != 2 || export["roomId"] != id {
		t.Fatalf("history export mismatch: %v", export)
	}

	req, err := http.NewRequest(http.MethodGet, roomURL+"/history?format=csv", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	csvRes, err := ana.Do(req)
	if err != nil {
		t.Fatalf("csv export: %v", err)
	}
	defer csvRes.Body.Close()
	if csvRes.StatusCode != http.StatusOK {
		t.Fatalf("csv status = %d", csvRes.StatusCode)
	}
	if ct := csvRes.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Fatalf("csv content type = %q", ct)
	}
	if cd := csvRes.Header.Get("Content-Disposition"); !strings.Contains(cd, "attachment") || !strings.Contains(cd, id) {
		t.Fatalf("csv content disposition = %q", cd)
	}
	raw, err := io.ReadAll(csvRes.Body)
	if err != nil {
		t.Fatalf("read csv: %v", err)
	}
	rows, err := csv.NewReader(strings.NewReader(string(raw))).ReadAll()
	if err != nil {
		t.Fatalf("parse csv: %v", err)
	}
	if len(rows) != 5 {
		t.Fatalf("csv rows = %d, want 5: %q", len(rows), raw)
	}
	if strings.Join(rows[0], ",") != "topic,deck,participant,vote,weight,revealed,consensus,recordedAt" {
		t.Fatalf("csv header = %v", rows[0])
	}
	if rows[1][0] != "'=SUM(1)" || rows[1][1] != "Fibonacci" || rows[1][2] != "Ana" || rows[1][3] != "5" || rows[1][5] != "true" {
		t.Fatalf("first csv row = %v", rows[1])
	}
	if rows[3][0] != "Next topic" {
		t.Fatalf("third csv row = %v", rows[3])
	}
	if strings.Contains(string(raw), ",=SUM(1),") {
		t.Fatalf("csv formula injection not neutralized: %q", raw)
	}

	res, _ = doJSON(t, ana, http.MethodGet, roomURL+"/history?format=xml", nil)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad export format = %d, want 400", res.StatusCode)
	}
}

func TestRoomQRAndPWAAssets(t *testing.T) {
	ts := newTestServer(t)
	ana := newClient(t, ts)
	res, payload := doJSON(t, ana, http.MethodPost, ts.URL+"/api/rooms", map[string]string{
		"name": "Ana", "roomName": "Sprint", "topic": "CTA", "deck": "fibonacci",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("create status = %d: %v", res.StatusCode, payload)
	}
	id, _ := payload["id"].(string)
	roomURL := ts.URL + "/api/rooms/" + id

	get := func(rawURL string) (*http.Response, []byte) {
		t.Helper()
		resp, err := ana.Get(rawURL)
		if err != nil {
			t.Fatalf("GET %s: %v", rawURL, err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read %s: %v", rawURL, err)
		}
		return resp, body
	}

	resp, body := get(roomURL + "/qr?base=" + "http%3A%2F%2Fexample.test")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("qr status = %d: %s", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "image/png" {
		t.Fatalf("qr content type = %q", ct)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("qr cache control = %q", cc)
	}
	sig := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	if len(body) < len(sig) || string(body[:len(sig)]) != string(sig) {
		t.Fatalf("qr body is not a PNG (len %d)", len(body))
	}

	resp, _ = get(roomURL + "/qr")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("qr without base status = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "image/png" {
		t.Fatalf("qr default content type = %q", ct)
	}

	for _, bad := range []string{
		"javascript:alert(1)",
		"http://example.test/path",
		"http://example.test?x=1",
		"ftp://example.test",
	} {
		resp, _ = get(roomURL + "/qr?base=" + urlQueryEscape(bad))
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("qr base %q status = %d, want 400", bad, resp.StatusCode)
		}
	}

	resp, _ = get(ts.URL + "/api/rooms/aaaaaaaaaaaaaaaa/qr")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("qr unknown room status = %d, want 404", resp.StatusCode)
	}

	resp, body = get(ts.URL + "/sw.js")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("sw.js status = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
		t.Fatalf("sw.js content type = %q", ct)
	}
	if allowed := resp.Header.Get("Service-Worker-Allowed"); allowed != "/" {
		t.Fatalf("sw.js Service-Worker-Allowed = %q", allowed)
	}
	if !strings.Contains(string(body), "addEventListener") {
		t.Fatalf("sw.js body unexpected: %q", body)
	}

	resp, body = get(ts.URL + "/manifest.webmanifest")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("manifest status = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/manifest+json" {
		t.Fatalf("manifest content type = %q", ct)
	}
	if !strings.Contains(string(body), "start_url") {
		t.Fatalf("manifest body unexpected: %q", body)
	}
}

func urlQueryEscape(raw string) string {
	return strings.NewReplacer(":", "%3A", "/", "%2F", "?", "%3F", "=", "%3D", "&", "%26", " ", "%20").Replace(raw)
}

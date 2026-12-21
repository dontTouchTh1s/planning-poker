// Command loadtest exercises a running Planning Poker server with the
// production load scenarios: room creation, 12 voters, SSE fan-out, and a
// reconnect storm.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type viewEvent struct {
	Revealed   bool      `json:"revealed"`
	VotedCount int       `json:"votedCount"`
	Seq        uint64    `json:"-"`
	At         time.Time `json:"-"`
}

type client struct {
	base string
	jar  http.CookieJar
	http *http.Client
	csrf string
}

func newClient(base string) (*client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	c := &client{
		base: base,
		jar:  jar,
		http: &http.Client{Jar: jar, Timeout: 20 * time.Second},
	}
	res, err := c.http.Get(base + "/")
	if err != nil {
		return nil, err
	}
	res.Body.Close()
	u, _ := url.Parse(base)
	for _, ck := range jar.Cookies(u) {
		if ck.Name == "pp_csrf" {
			c.csrf = ck.Value
		}
	}
	if c.csrf == "" {
		return nil, fmt.Errorf("server did not issue pp_csrf cookie")
	}
	return c, nil
}

func (c *client) post(path string, body any) (int, []byte, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	var lastErr error
	deadline := time.Now().Add(5 * time.Second)
	for {
		req, err := http.NewRequest(http.MethodPost, c.base+path, bytes.NewReader(payload))
		if err != nil {
			return 0, nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", c.csrf)
		res, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			if time.Now().After(deadline) {
				return 0, nil, fmt.Errorf("request failed after retries: %w", lastErr)
			}
			time.Sleep(50 * time.Millisecond)
			continue
		}
		data, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode == http.StatusTooManyRequests {
			if time.Now().After(deadline) {
				return res.StatusCode, data, fmt.Errorf("rate limited: %s", strings.TrimSpace(string(data)))
			}
			time.Sleep(100 * time.Millisecond)
			continue
		}
		return res.StatusCode, data, nil
	}
}

type sseStream struct {
	resp      *http.Response
	ch        chan viewEvent
	events    *atomic.Uint64
	closeOnce sync.Once
}

func (c *client) openSSE(roomID string, timeout time.Duration) (*sseStream, error) {
	sc := &http.Client{Jar: c.jar, Timeout: 0}
	deadline := time.Now().Add(timeout)
	for {
		req, err := http.NewRequest(http.MethodGet, c.base+"/api/rooms/"+roomID+"/events", nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "text/event-stream")
		res, err := sc.Do(req)
		if err != nil {
			if time.Now().After(deadline) {
				return nil, err
			}
			time.Sleep(100 * time.Millisecond)
			continue
		}
		if res.StatusCode == http.StatusTooManyRequests {
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			if time.Now().After(deadline) {
				return nil, fmt.Errorf("sse stream rejected: %s", strings.TrimSpace(string(body)))
			}
			time.Sleep(100 * time.Millisecond)
			continue
		}
		if res.StatusCode != http.StatusOK {
			res.Body.Close()
			return nil, fmt.Errorf("sse status %d", res.StatusCode)
		}
		st := &sseStream{resp: res, ch: make(chan viewEvent, 1024), events: &atomic.Uint64{}}
		go st.read()
		return st, nil
	}
}

func (s *sseStream) read() {
	defer close(s.ch)
	sc := bufio.NewScanner(s.resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	var data strings.Builder
	var seq uint64
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "id: "):
			var parsed uint64
			if _, err := fmt.Sscanf(line, "id: %d", &parsed); err == nil {
				seq = parsed
			}
		case strings.HasPrefix(line, "data: "):
			data.WriteString(strings.TrimPrefix(line, "data: "))
		case line == "":
			if data.Len() == 0 {
				continue
			}
			var ev viewEvent
			if err := json.Unmarshal([]byte(data.String()), &ev); err == nil {
				ev.Seq = seq
				ev.At = time.Now()
				s.events.Add(1)
				select {
				case s.ch <- ev:
				default:
				}
			}
			data.Reset()
		}
	}
}

func (s *sseStream) waitFor(timeout time.Duration, pred func(viewEvent) bool) (viewEvent, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case ev, ok := <-s.ch:
			if !ok {
				return viewEvent{}, fmt.Errorf("stream closed")
			}
			if pred(ev) {
				return ev, nil
			}
		case <-timer.C:
			return viewEvent{}, fmt.Errorf("timeout waiting for view update")
		}
	}
}

func (s *sseStream) Close() {
	s.closeOnce.Do(func() { s.resp.Body.Close() })
}

var voteValues = []string{"1", "2", "3", "5", "8", "13", "21", "34"}

func main() {
	base := flag.String("base", "http://127.0.0.1:8080", "server base URL")
	voters := flag.Int("voters", 11, "voters per room (facilitator makes 12 participants)")
	rooms := flag.Int("rooms", 5, "rooms to create")
	rounds := flag.Int("rounds", 10, "voting rounds per room")
	reconnects := flag.Int("reconnects", 10, "reconnect cycles per voter")
	timeout := flag.Duration("timeout", 15*time.Second, "per-operation timeout")
	flag.Parse()

	if *voters < 1 || *rooms < 1 || *rounds < 1 {
		fmt.Fprintln(os.Stderr, "voters, rooms, and rounds must be positive")
		os.Exit(2)
	}
	if err := run(*base, *voters, *rooms, *rounds, *reconnects, *timeout); err != nil {
		fmt.Fprintln(os.Stderr, "loadtest failed:", err)
		os.Exit(1)
	}
}

func run(base string, voters, rooms, rounds, reconnects int, timeout time.Duration) error {
	moderator, err := newClient(base)
	if err != nil {
		return err
	}

	start := time.Now()
	var roomIDs []string
	for i := 0; i < rooms; i++ {
		st, body, err := moderator.post("/api/rooms", map[string]any{
			"name":  "moderator",
			"topic": fmt.Sprintf("Load test room %d", i+1),
		})
		if err != nil {
			return err
		}
		if st != http.StatusOK {
			return fmt.Errorf("create room status %d: %s", st, body)
		}
		var out struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(body, &out); err != nil || out.ID == "" {
			return fmt.Errorf("create room response: %s", body)
		}
		roomIDs = append(roomIDs, out.ID)
	}
	fmt.Printf("room creation: %d room(s) in %s\n", rooms, time.Since(start).Round(time.Millisecond))

	clients := make([]*client, voters)
	var wg sync.WaitGroup
	joinErrs := make(chan error, voters)
	for i := 0; i < voters; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c, err := newClient(base)
			if err != nil {
				joinErrs <- err
				return
			}
			clients[i] = c
		}(i)
	}
	wg.Wait()
	close(joinErrs)
	for err := range joinErrs {
		return err
	}

	roomID := roomIDs[0]
	joinStart := time.Now()
	for i, c := range clients {
		st, body, err := c.post("/api/rooms/"+roomID+"/join", map[string]any{
			"name": fmt.Sprintf("voter-%02d", i+1),
			"role": "voter",
		})
		if err != nil {
			return err
		}
		if st != http.StatusOK {
			return fmt.Errorf("join status %d: %s", st, body)
		}
	}
	fmt.Printf("voter join: %d voter(s) + facilitator = %d participants in %s\n", voters, voters+1, time.Since(joinStart).Round(time.Millisecond))

	streams := make([]*sseStream, voters)
	for i, c := range clients {
		st, err := c.openSSE(roomID, timeout)
		if err != nil {
			return fmt.Errorf("open sse for voter %d: %w", i+1, err)
		}
		if _, err := st.waitFor(timeout, func(viewEvent) bool { return true }); err != nil {
			st.Close()
			return fmt.Errorf("initial sse event for voter %d: %w", i+1, err)
		}
		streams[i] = st
	}
	defer func() {
		for _, st := range streams {
			st.Close()
		}
	}()

	var totalFanout time.Duration
	var maxFanout time.Duration
	var totalEvents uint64
	for round := 0; round < rounds; round++ {
		for i, c := range clients {
			value := voteValues[(round+i)%len(voteValues)]
			st, body, err := c.post("/api/rooms/"+roomID+"/vote", map[string]any{"value": value})
			if err != nil {
				return err
			}
			if st != http.StatusOK {
				return fmt.Errorf("vote status %d: %s", st, body)
			}
		}
		for i, stream := range streams {
			if _, err := stream.waitFor(timeout, func(ev viewEvent) bool { return ev.VotedCount == voters }); err != nil {
				return fmt.Errorf("round %d: voter %d did not see all votes: %w", round+1, i+1, err)
			}
		}

		st, body, err := moderator.post("/api/rooms/"+roomID+"/reveal", map[string]any{})
		if err != nil {
			return err
		}
		if st != http.StatusOK {
			return fmt.Errorf("reveal status %d: %s", st, body)
		}
		revealStart := time.Now()
		var roundLatency time.Duration
		var latencyMu sync.Mutex
		var fanoutWG sync.WaitGroup
		roundErrs := make(chan error, voters)
		for i, stream := range streams {
			fanoutWG.Add(1)
			go func(i int, stream *sseStream) {
				defer fanoutWG.Done()
				ev, err := stream.waitFor(timeout, func(ev viewEvent) bool { return ev.Revealed })
				if err != nil {
					roundErrs <- fmt.Errorf("round %d: voter %d reveal fan-out: %w", round+1, i+1, err)
					return
				}
				latency := ev.At.Sub(revealStart)
				latencyMu.Lock()
				if latency > roundLatency {
					roundLatency = latency
				}
				latencyMu.Unlock()
			}(i, stream)
		}
		fanoutWG.Wait()
		close(roundErrs)
		for err := range roundErrs {
			return err
		}
		totalFanout += roundLatency
		if roundLatency > maxFanout {
			maxFanout = roundLatency
		}

		st, body, err = moderator.post("/api/rooms/"+roomID+"/reset", map[string]any{})
		if err != nil {
			return err
		}
		if st != http.StatusOK {
			return fmt.Errorf("reset status %d: %s", st, body)
		}
		for i, stream := range streams {
			if _, err := stream.waitFor(timeout, func(ev viewEvent) bool {
				return !ev.Revealed && ev.VotedCount == 0
			}); err != nil {
				return fmt.Errorf("round %d: voter %d reset fan-out: %w", round+1, i+1, err)
			}
		}
	}
	for _, stream := range streams {
		totalEvents += stream.events.Load()
	}
	avg := totalFanout / time.Duration(rounds)
	fmt.Printf("sse fan-out: rooms=%d voters=%d rounds=%d avg-max-latency=%s max=%s events=%d\n",
		rooms, voters, rounds, avg.Round(time.Microsecond), maxFanout.Round(time.Microsecond), totalEvents)

	// Close the long-lived fan-out streams before measuring reconnects so the
	// per-IP stream cap is not consumed by the previous scenario.
	for _, st := range streams {
		st.Close()
	}

	reconnectStart := time.Now()
	var stormFailures atomic.Uint64
	var stormErrSample string
	var stormErrMu sync.Mutex
	recordFailure := func(err error) {
		stormFailures.Add(1)
		stormErrMu.Lock()
		if stormErrSample == "" {
			stormErrSample = err.Error()
		}
		stormErrMu.Unlock()
	}
	var stormWG sync.WaitGroup
	for i, c := range clients {
		stormWG.Add(1)
		go func(i int, c *client) {
			defer stormWG.Done()
			for n := 0; n < reconnects; n++ {
				st, err := c.openSSE(roomID, timeout)
				if err != nil {
					recordFailure(err)
					continue
				}
				if _, err := st.waitFor(timeout, func(viewEvent) bool { return true }); err != nil {
					recordFailure(err)
				}
				st.Close()
			}
		}(i, c)
	}
	stormWG.Wait()
	fmt.Printf("reconnect storm: %d voter(s) x %d = %d streams in %s, failures=%d\n",
		voters, reconnects, voters*reconnects, time.Since(reconnectStart).Round(time.Millisecond), stormFailures.Load())
	if stormFailures.Load() > 0 {
		return fmt.Errorf("%d reconnect(s) failed: %s", stormFailures.Load(), stormErrSample)
	}
	return nil
}

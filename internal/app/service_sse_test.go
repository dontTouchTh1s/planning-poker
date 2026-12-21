package app_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"planningpoker/internal/adapters/system"
	"planningpoker/internal/app"
	"planningpoker/internal/domain"
)

type stepClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *stepClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *stepClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func TestRevealRequiresVotes(t *testing.T) {
	ctx := context.Background()
	svc := newService()
	id, err := svc.CreateRoom(ctx, app.CreateRoomInput{
		Name:       "Ana",
		RoomName:   "Room",
		Topic:      "Topic",
		Deck:       "fibonacci",
		ViewerHash: "ana",
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	if err := svc.Reveal(ctx, id, "ana"); kindOf(t, err) != app.KindInvalid {
		t.Fatalf("Reveal with no votes = %v, want invalid", err)
	}
	if err := svc.Vote(ctx, id, "ana", "5"); err != nil {
		t.Fatalf("Vote: %v", err)
	}
	if err := svc.Reveal(ctx, id, "ana"); err != nil {
		t.Fatalf("Reveal after vote: %v", err)
	}
}

func TestRejoinWithEmptyNameKeepsName(t *testing.T) {
	ctx := context.Background()
	svc := newService()
	id, err := svc.CreateRoom(ctx, app.CreateRoomInput{
		Name:       "Ana",
		RoomName:   "Room",
		Topic:      "Topic",
		Deck:       "fibonacci",
		ViewerHash: "ana",
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	if err := svc.Join(ctx, id, "ben", "Ben"); err != nil {
		t.Fatalf("Join: %v", err)
	}
	if err := svc.Join(ctx, id, "ben", "   "); err != nil {
		t.Fatalf("re-join: %v", err)
	}
	view, err := svc.State(ctx, id, "ben")
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	for _, p := range view.Participants {
		if p.IsSelf && p.Name != "Ben" {
			t.Fatalf("name was overwritten: %q", p.Name)
		}
	}
}

func TestSubscriptionCoalescesUpdates(t *testing.T) {
	ctx := context.Background()
	clk := &stepClock{t: time.Now()}
	svc := app.NewService(clk, system.IDGenerator{}, newMemRepo())
	id, err := svc.CreateRoom(ctx, app.CreateRoomInput{
		Name:       "Ana",
		RoomName:   "Room",
		Topic:      "Topic",
		Deck:       "fibonacci",
		ViewerHash: "ana",
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	sub, err := svc.Subscribe(id, "ana")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	if _, seq, ok := sub.Snapshot(); !ok || seq != sub.InitialSeq {
		t.Fatalf("unexpected initial snapshot: ok=%v seq=%d want=%d", ok, seq, sub.InitialSeq)
	}

	for i := 0; i < 20; i++ {
		if err := svc.Vote(ctx, id, "ana", "5"); err != nil {
			t.Fatalf("Vote %d: %v", i, err)
		}
	}
	select {
	case <-sub.Notify():
	case <-time.After(time.Second):
		t.Fatal("expected a notification")
	}
	data, seq, ok := sub.Snapshot()
	if !ok || seq <= sub.InitialSeq || len(data) == 0 {
		t.Fatalf("unexpected latest snapshot: ok=%v seq=%d", ok, seq)
	}
	select {
	case <-sub.Notify():
		t.Fatal("updates were not coalesced into a single notification")
	default:
	}

	sub.Close()
	if _, _, ok := sub.Snapshot(); ok {
		t.Fatal("snapshot still available after Close")
	}
	sub.Close()
}

func TestGCClosesSubscribersOfIdleRooms(t *testing.T) {
	ctx := context.Background()
	clk := &stepClock{t: time.Now()}
	svc := app.NewService(clk, system.IDGenerator{}, newMemRepo())
	id, err := svc.CreateRoom(ctx, app.CreateRoomInput{
		Name:       "Ana",
		RoomName:   "Room",
		Topic:      "Topic",
		Deck:       "fibonacci",
		ViewerHash: "ana",
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	sub, err := svc.Subscribe(id, "ana")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	clk.Advance(domain.RoomExpiry + time.Minute)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go svc.RunGC(runCtx, 5*time.Millisecond)

	select {
	case <-sub.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("subscriber was not closed on eviction")
	}
	if svc.Exists(id) {
		t.Fatal("idle room was not evicted")
	}
}

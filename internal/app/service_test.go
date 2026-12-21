package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"planningpoker/internal/adapters/system"
	"planningpoker/internal/app"
	"planningpoker/internal/domain"
	"planningpoker/internal/ports"
)

type memRepo struct {
	rooms map[string]*domain.Room
}

func newMemRepo() *memRepo { return &memRepo{rooms: map[string]*domain.Room{}} }

func (m *memRepo) Save(_ context.Context, room *domain.Room) error {
	m.rooms[room.ID] = room
	return nil
}

func (m *memRepo) Delete(_ context.Context, ids []string) error {
	for _, id := range ids {
		delete(m.rooms, id)
	}
	return nil
}

func (m *memRepo) Load(_ context.Context, _ time.Time) ([]*domain.Room, error) {
	var rooms []*domain.Room
	for _, room := range m.rooms {
		rooms = append(rooms, room)
	}
	return rooms, nil
}

func (m *memRepo) Ping(_ context.Context) error { return nil }

func (m *memRepo) Close() error { return nil }

var _ ports.RoomRepository = (*memRepo)(nil)

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

func kindOf(t *testing.T, err error) app.Kind {
	t.Helper()
	var appErr *app.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("expected *app.Error, got %v", err)
	}
	return appErr.Kind
}

func newService() *app.Service {
	return app.NewService(fixedClock{t: time.Now()}, system.IDGenerator{}, newMemRepo())
}

func TestSessionFlow(t *testing.T) {
	ctx := context.Background()
	svc := newService()

	id, err := svc.CreateRoom(ctx, app.CreateRoomInput{
		Name:       "Ana",
		RoomName:   "Sprint 42",
		Topic:      "Checkout CTA",
		Deck:       "fibonacci",
		ViewerHash: "ana",
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}

	view, err := svc.State(ctx, id, "ana")
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if !view.IsModerator || len(view.Participants) != 1 {
		t.Fatalf("unexpected initial view: %+v", view)
	}

	if err := svc.Join(ctx, id, "ben", "Ben"); err != nil {
		t.Fatalf("Join: %v", err)
	}
	if err := svc.Vote(ctx, id, "ben", "5"); err != nil {
		t.Fatalf("Vote ben: %v", err)
	}
	if err := svc.Vote(ctx, id, "ana", "8"); err != nil {
		t.Fatalf("Vote ana: %v", err)
	}

	if err := svc.Reveal(ctx, id, "ben"); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("non-moderator reveal = %v, want forbidden", err)
	}
	if err := svc.Reveal(ctx, id, "ana"); err != nil {
		t.Fatalf("Reveal: %v", err)
	}

	view, err = svc.State(ctx, id, "ana")
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if view.VotedCount != 2 || view.Stats == nil || view.Stats.Average != 6.5 {
		t.Fatalf("unexpected revealed view: %+v", view)
	}

	if err := svc.Vote(ctx, id, "ghost", "3"); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("unknown viewer vote = %v, want forbidden", err)
	}
	if err := svc.Vote(ctx, id, "ben", "7"); kindOf(t, err) != app.KindInvalid {
		t.Fatalf("invalid card vote = %v, want invalid", err)
	}
	if err := svc.Reset(ctx, id, "ana"); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	view, err = svc.State(ctx, id, "ana")
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if view.VotedCount != 0 || view.Revealed || view.Stats != nil {
		t.Fatalf("reset did not clear room: %+v", view)
	}
}

func TestWeightsAndWatchers(t *testing.T) {
	ctx := context.Background()
	svc := newService()

	id, err := svc.CreateRoom(ctx, app.CreateRoomInput{
		Name:       "Ana",
		RoomName:   "Sprint 42",
		Topic:      "Checkout CTA",
		Deck:       "fibonacci",
		ViewerHash: "ana",
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	if err := svc.Join(ctx, id, "ben", "Ben"); err != nil {
		t.Fatalf("Join: %v", err)
	}
	if err := svc.Vote(ctx, id, "ana", "8"); err != nil {
		t.Fatalf("Vote ana: %v", err)
	}
	if err := svc.Vote(ctx, id, "ben", "5"); err != nil {
		t.Fatalf("Vote ben: %v", err)
	}

	view, _ := svc.State(ctx, id, "ana")
	benID := ""
	for _, p := range view.Participants {
		if p.Name == "Ben" {
			benID = p.ID
		}
		if p.Weight != 1 {
			t.Fatalf("default weight = %v, want 1", p.Weight)
		}
	}
	if benID == "" {
		t.Fatal("Ben not found")
	}

	weight := 3.0
	if err := svc.SetParticipant(ctx, id, "ben", benID, &weight, nil); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("non-moderator weight change = %v, want forbidden", err)
	}
	if err := svc.SetParticipant(ctx, id, "ana", benID, &weight, nil); err != nil {
		t.Fatalf("SetParticipant weight: %v", err)
	}
	if err := svc.Reveal(ctx, id, "ana"); err != nil {
		t.Fatalf("Reveal: %v", err)
	}
	view, _ = svc.State(ctx, id, "ana")
	if view.Stats == nil || view.Stats.Average != 5.75 || view.Stats.WeightSum != 4 {
		t.Fatalf("weighted stats = %+v, want avg 5.75 sum 4", view.Stats)
	}

	role := "watcher"
	if err := svc.SetParticipant(ctx, id, "ana", benID, nil, &role); err != nil {
		t.Fatalf("SetParticipant watcher: %v", err)
	}
	if err := svc.Vote(ctx, id, "ben", "5"); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("watcher vote = %v, want forbidden", err)
	}
	view, _ = svc.State(ctx, id, "ben")
	if !view.IsWatcher || view.VoterCount != 1 || view.WatcherCount != 1 {
		t.Fatalf("watcher view = %+v", view)
	}
	if view.Participants[1].Vote != "" {
		t.Fatalf("watcher vote not cleared: %+v", view.Participants[1])
	}

	role = "watcher"
	if err := svc.SetParticipant(ctx, id, "ana", view.Participants[0].ID, nil, &role); kindOf(t, err) != app.KindInvalid {
		t.Fatalf("moderator as watcher = %v, want invalid", err)
	}

	if err := svc.SetParticipant(ctx, id, "ana", benID, &weight, nil); err != nil {
		t.Fatalf("restore weight: %v", err)
	}
	if err := svc.SetTopic(ctx, id, "ana", "Next topic", "fibonacci"); err != nil {
		t.Fatalf("SetTopic: %v", err)
	}
	view, _ = svc.State(ctx, id, "ana")
	for _, p := range view.Participants {
		if p.Weight != 1 {
			t.Fatalf("weight not reset for new topic: %+v", p)
		}
	}
	if view.Participants[1].Role != "watcher" {
		t.Fatalf("watcher role should persist across topics: %+v", view.Participants[1])
	}

	if err := svc.JoinWithRole(ctx, id, "cat", "Cat", "watcher"); err != nil {
		t.Fatalf("JoinWithRole watcher: %v", err)
	}
	view, _ = svc.State(ctx, id, "cat")
	if !view.IsWatcher {
		t.Fatalf("join as watcher not applied: %+v", view)
	}
}

func TestUnknownRoom(t *testing.T) {
	svc := newService()
	if _, err := svc.State(context.Background(), "missing", ""); kindOf(t, err) != app.KindNotFound {
		t.Fatalf("State on missing room = %v, want not found", err)
	}
}

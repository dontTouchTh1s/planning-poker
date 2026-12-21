package app_test

import (
	"context"
	"testing"
	"time"

	"planningpoker/internal/adapters/system"
	"planningpoker/internal/app"
)

func newLifecycleService() (*app.Service, *memRepo) {
	repo := newMemRepo()
	return app.NewService(fixedClock{t: time.Now()}, system.IDGenerator{}, repo), repo
}

func createRoom(t *testing.T, svc *app.Service, viewer, passcode string) app.CreateRoomResult {
	t.Helper()
	res, err := svc.CreateRoomWithRecovery(context.Background(), app.CreateRoomInput{
		Name:       "Ana",
		RoomName:   "Sprint",
		Topic:      "CTA",
		Deck:       "fibonacci",
		Passcode:   passcode,
		ViewerHash: viewer,
	})
	if err != nil {
		t.Fatalf("CreateRoomWithRecovery: %v", err)
	}
	if res.ID == "" || res.RecoveryCode == "" {
		t.Fatalf("missing create result fields: %+v", res)
	}
	return res
}

func TestPasscodeAndLockedRoom(t *testing.T) {
	ctx := context.Background()
	svc, _ := newLifecycleService()
	res := createRoom(t, svc, "ana", "open-sesame")

	if err := svc.Join(ctx, res.ID, "ben", "Ben"); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("join without passcode = %v, want forbidden", err)
	}
	if err := svc.JoinWithPasscode(ctx, res.ID, "ben", "Ben", "voter", "wrong"); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("join with wrong passcode = %v, want forbidden", err)
	}
	if err := svc.JoinWithPasscode(ctx, res.ID, "ben", "Ben", "voter", "open-sesame"); err != nil {
		t.Fatalf("join with passcode: %v", err)
	}
	if err := svc.Join(ctx, res.ID, "ana", "Ana"); err != nil {
		t.Fatalf("existing participant rejoin should not need passcode: %v", err)
	}
	view, err := svc.State(ctx, res.ID, "ben")
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if !view.PasscodeRequired {
		t.Fatal("passcodeRequired = false")
	}
	if err := svc.SetPasscode(ctx, res.ID, "ben", "newpass"); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("non-moderator set passcode = %v, want forbidden", err)
	}
	if err := svc.SetPasscode(ctx, res.ID, "ana", "x"); kindOf(t, err) != app.KindInvalid {
		t.Fatalf("short passcode = %v, want invalid", err)
	}
	if err := svc.SetPasscode(ctx, res.ID, "ana", "newpass"); err != nil {
		t.Fatalf("SetPasscode: %v", err)
	}
	if err := svc.JoinWithPasscode(ctx, res.ID, "cat", "Cat", "voter", "open-sesame"); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("old passcode accepted = %v", err)
	}
	if err := svc.JoinWithPasscode(ctx, res.ID, "cat", "Cat", "voter", "newpass"); err != nil {
		t.Fatalf("new passcode rejected: %v", err)
	}
	if err := svc.SetPasscode(ctx, res.ID, "ana", ""); err != nil {
		t.Fatalf("clear passcode: %v", err)
	}
	view, _ = svc.State(ctx, res.ID, "ana")
	if view.PasscodeRequired {
		t.Fatal("passcodeRequired still true after clearing")
	}
	if err := svc.Join(ctx, res.ID, "dan", "Dan"); err != nil {
		t.Fatalf("join after clear: %v", err)
	}

	if err := svc.SetLocked(ctx, res.ID, "ben", true); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("non-moderator lock = %v, want forbidden", err)
	}
	if err := svc.SetLocked(ctx, res.ID, "ana", true); err != nil {
		t.Fatalf("SetLocked: %v", err)
	}
	if err := svc.Join(ctx, res.ID, "eve", "Eve"); kindOf(t, err) != app.KindConflict {
		t.Fatalf("join locked room = %v, want conflict", err)
	}
	if err := svc.Join(ctx, res.ID, "ben", "Ben"); err != nil {
		t.Fatalf("existing participant rejoin locked room: %v", err)
	}
	if err := svc.SetLocked(ctx, res.ID, "ana", false); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if err := svc.Join(ctx, res.ID, "eve", "Eve"); err != nil {
		t.Fatalf("join after unlock: %v", err)
	}
}

func TestFacilitatorLifecycle(t *testing.T) {
	ctx := context.Background()
	svc, repo := newLifecycleService()
	res := createRoom(t, svc, "ana", "")
	id := res.ID
	for _, viewer := range []string{"ben", "cat"} {
		if err := svc.Join(ctx, id, viewer, viewer); err != nil {
			t.Fatalf("Join %s: %v", viewer, err)
		}
	}
	if err := svc.JoinWithRole(ctx, id, "eve", "Eve", "watcher"); err != nil {
		t.Fatalf("Join watcher: %v", err)
	}
	view, _ := svc.State(ctx, id, "ben")
	ids := map[string]string{}
	for _, p := range view.Participants {
		ids[p.Name] = p.ID
	}

	benSub, err := svc.Subscribe(id, "ben")
	if err != nil {
		t.Fatalf("Subscribe ben: %v", err)
	}
	defer benSub.Close()
	eveSub, err := svc.Subscribe(id, "eve")
	if err != nil {
		t.Fatalf("Subscribe eve: %v", err)
	}

	if err := svc.Kick(ctx, id, "ana", ids["Ana"]); kindOf(t, err) != app.KindInvalid {
		t.Fatalf("kick self = %v, want invalid", err)
	}
	if err := svc.Kick(ctx, id, "ben", ids["cat"]); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("non-moderator kick = %v, want forbidden", err)
	}
	if err := svc.Kick(ctx, id, "ana", ids["Eve"]); err != nil {
		t.Fatalf("Kick eve: %v", err)
	}
	select {
	case <-eveSub.Done():
	default:
		t.Fatal("kicked participant stream was not closed")
	}

	if err := svc.Transfer(ctx, id, "ana", "bad"); kindOf(t, err) != app.KindInvalid {
		t.Fatalf("transfer to invalid id = %v, want invalid", err)
	}
	if err := svc.Transfer(ctx, id, "ana", ids["Eve"]); kindOf(t, err) != app.KindNotFound {
		t.Fatalf("transfer to removed participant = %v, want not found", err)
	}
	if err := svc.Transfer(ctx, id, "ana", ids["ben"]); err != nil {
		t.Fatalf("Transfer to Ben: %v", err)
	}
	if err := svc.Reveal(ctx, id, "ana"); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("old facilitator reveal = %v, want forbidden", err)
	}
	if err := svc.Vote(ctx, id, "ana", "5"); err != nil {
		t.Fatalf("Vote ana: %v", err)
	}
	if err := svc.Vote(ctx, id, "ben", "8"); err != nil {
		t.Fatalf("Vote ben: %v", err)
	}
	if err := svc.Reveal(ctx, id, "ben"); err != nil {
		t.Fatalf("new facilitator reveal: %v", err)
	}

	if err := svc.Reclaim(ctx, id, "ana", "nope"); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("reclaim with wrong code = %v, want forbidden", err)
	}
	if err := svc.Reclaim(ctx, id, "ben", res.RecoveryCode); err != nil {
		t.Fatalf("reclaim by current facilitator: %v", err)
	}
	if err := svc.Reclaim(ctx, id, "ana", res.RecoveryCode); err != nil {
		t.Fatalf("Reclaim by Ana: %v", err)
	}
	view, _ = svc.State(ctx, id, "ana")
	if !view.IsModerator {
		t.Fatal("Ana did not reclaim facilitator")
	}
	if err := svc.JoinWithRole(ctx, id, "fay", "Fay", "watcher"); err != nil {
		t.Fatalf("Join watcher Fay: %v", err)
	}
	if err := svc.Reclaim(ctx, id, "fay", res.RecoveryCode); kindOf(t, err) != app.KindInvalid {
		t.Fatalf("watcher reclaim = %v, want invalid", err)
	}

	if err := svc.Kick(ctx, id, "ana", ids["ben"]); err != nil {
		t.Fatalf("Kick ben: %v", err)
	}
	select {
	case <-benSub.Done():
	default:
		t.Fatal("kicked Ben's stream was not closed")
	}
	if err := svc.Join(ctx, id, "ben", "Ben"); err != nil {
		t.Fatalf("rejoin after kick: %v", err)
	}

	if err := svc.Leave(ctx, id, "ben"); err != nil {
		t.Fatalf("Leave ben: %v", err)
	}
	if err := svc.Transfer(ctx, id, "ana", ids["cat"]); err != nil {
		t.Fatalf("Transfer to Cat: %v", err)
	}
	if err := svc.Leave(ctx, id, "cat"); err != nil {
		t.Fatalf("Leave cat: %v", err)
	}
	view, _ = svc.State(ctx, id, "ana")
	if !view.IsModerator {
		t.Fatal("facilitator was not handed to Ana after Cat left")
	}
	view, _ = svc.State(ctx, id, "fay")
	if len(view.Participants) != 2 || view.WatcherCount != 1 {
		t.Fatalf("unexpected participants after leaves: %+v", view.Participants)
	}

	if err := svc.Leave(ctx, id, "ana"); err != nil {
		t.Fatalf("Leave ana: %v", err)
	}
	view, _ = svc.State(ctx, id, "fay")
	if !view.IsModerator || view.IsWatcher {
		t.Fatalf("watcher fallback was not promoted: %+v", view)
	}
	if err := svc.Leave(ctx, id, "fay"); err != nil {
		t.Fatalf("Leave fay: %v", err)
	}
	if _, err := svc.State(ctx, id, "fay"); kindOf(t, err) != app.KindNotFound {
		t.Fatalf("empty room was not deleted: %v", err)
	}
	if len(repo.rooms) != 0 {
		t.Fatalf("repository still has rooms: %+v", repo.rooms)
	}
}

func TestQueueNextTopicHistoryAndTimer(t *testing.T) {
	ctx := context.Background()
	svc, _ := newLifecycleService()
	start := time.Now()
	res := createRoom(t, svc, "ana", "")
	id := res.ID
	if err := svc.Join(ctx, id, "ben", "Ben"); err != nil {
		t.Fatalf("Join ben: %v", err)
	}
	view, _ := svc.State(ctx, id, "ben")
	var anaID, benID string
	for _, p := range view.Participants {
		if p.Name == "Ana" {
			anaID = p.ID
		} else {
			benID = p.ID
		}
	}

	if err := svc.SetQueue(ctx, id, "ben", []string{"X"}); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("non-moderator queue = %v, want forbidden", err)
	}
	if err := svc.SetQueue(ctx, id, "ana", []string{"  Next topic  ", "", "Third"}); err != nil {
		t.Fatalf("SetQueue: %v", err)
	}
	if err := svc.NextTopic(ctx, id, "ben"); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("non-moderator next topic = %v, want forbidden", err)
	}
	if err := svc.SetTimer(ctx, id, "ana", 5); kindOf(t, err) != app.KindInvalid {
		t.Fatalf("short timer = %v, want invalid", err)
	}
	if err := svc.SetTimer(ctx, id, "ana", 3601); kindOf(t, err) != app.KindInvalid {
		t.Fatalf("long timer = %v, want invalid", err)
	}
	if err := svc.SetTimer(ctx, id, "ana", 60); err != nil {
		t.Fatalf("SetTimer: %v", err)
	}
	view, _ = svc.State(ctx, id, "ana")
	if view.TimerEndsAt == nil || view.TimerEndsAt.Before(start.Add(50*time.Second)) {
		t.Fatalf("timer not set: %+v", view.TimerEndsAt)
	}
	if err := svc.SetTimer(ctx, id, "ana", 0); err != nil {
		t.Fatalf("clear timer: %v", err)
	}
	view, _ = svc.State(ctx, id, "ana")
	if view.TimerEndsAt != nil {
		t.Fatalf("timer not cleared: %v", view.TimerEndsAt)
	}

	if err := svc.Vote(ctx, id, "ana", "5"); err != nil {
		t.Fatalf("Vote ana: %v", err)
	}
	if err := svc.Vote(ctx, id, "ben", "8"); err != nil {
		t.Fatalf("Vote ben: %v", err)
	}
	if err := svc.Reveal(ctx, id, "ana"); err != nil {
		t.Fatalf("Reveal: %v", err)
	}
	if err := svc.SetTimer(ctx, id, "ana", 120); err != nil {
		t.Fatalf("SetTimer before next: %v", err)
	}
	if err := svc.NextTopic(ctx, id, "ana"); err != nil {
		t.Fatalf("NextTopic: %v", err)
	}
	view, _ = svc.State(ctx, id, "ben")
	if view.Topic != "Next topic" || len(view.Queue) != 1 || view.Queue[0] != "Third" {
		t.Fatalf("topic queue mismatch: topic=%q queue=%v", view.Topic, view.Queue)
	}
	if view.Revealed || view.VotedCount != 0 || view.TimerEndsAt != nil {
		t.Fatalf("round was not reset: %+v", view)
	}
	if len(view.History) != 1 {
		t.Fatalf("history len = %d, want 1", len(view.History))
	}
	round := view.History[0]
	if round.Topic != "CTA" || round.DeckName != "Fibonacci" || len(round.Votes) != 2 || round.Stats == nil || !round.At.After(start.Add(-time.Second)) {
		t.Fatalf("archived round mismatch: %+v", round)
	}

	if err := svc.Vote(ctx, id, "ana", "3"); err != nil {
		t.Fatalf("Vote ana round 2: %v", err)
	}
	if err := svc.Reveal(ctx, id, "ana"); err != nil {
		t.Fatalf("Reveal round 2: %v", err)
	}
	if err := svc.SetTopic(ctx, id, "ana", "Manual topic", "tshirt"); err != nil {
		t.Fatalf("SetTopic: %v", err)
	}
	view, _ = svc.State(ctx, id, "ana")
	if len(view.History) != 2 || view.History[1].Topic != "Next topic" || view.History[1].Deck != "fibonacci" || view.Deck != "tshirt" {
		t.Fatalf("SetTopic history archive mismatch: %+v", view.History)
	}

	if err := svc.Vote(ctx, id, "ana", "M"); err != nil {
		t.Fatalf("Vote unrevealed: %v", err)
	}
	if err := svc.Reset(ctx, id, "ana"); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	view, _ = svc.State(ctx, id, "ana")
	if len(view.History) != 2 {
		t.Fatalf("unrevealed reset was archived: history len %d", len(view.History))
	}

	if err := svc.NextTopic(ctx, id, "ana"); err != nil {
		t.Fatalf("NextTopic to Third: %v", err)
	}
	view, _ = svc.State(ctx, id, "ana")
	if view.Topic != "Third" || len(view.Queue) != 0 {
		t.Fatalf("second NextTopic mismatch: %+v", view)
	}
	if err := svc.NextTopic(ctx, id, "ana"); kindOf(t, err) != app.KindInvalid {
		t.Fatalf("NextTopic with empty queue = %v, want invalid", err)
	}
	if err := svc.SetQueue(ctx, id, "ana", make([]string, 51)); kindOf(t, err) != app.KindInvalid {
		t.Fatalf("oversized queue = %v, want invalid", err)
	}
	_ = anaID
	_ = benID
}

func TestExtendAndDeleteRoom(t *testing.T) {
	ctx := context.Background()
	svc, repo := newLifecycleService()
	res := createRoom(t, svc, "ana", "")
	id := res.ID
	if err := svc.Join(ctx, id, "ben", "Ben"); err != nil {
		t.Fatalf("Join ben: %v", err)
	}
	if err := svc.Extend(ctx, id, "ben"); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("non-moderator extend = %v, want forbidden", err)
	}
	if err := svc.Extend(ctx, id, "ana"); err != nil {
		t.Fatalf("Extend: %v", err)
	}
	sub, err := svc.Subscribe(id, "ben")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer sub.Close()
	if err := svc.DeleteRoom(ctx, id, "ben"); kindOf(t, err) != app.KindForbidden {
		t.Fatalf("non-moderator delete = %v, want forbidden", err)
	}
	if err := svc.DeleteRoom(ctx, id, "ana"); err != nil {
		t.Fatalf("DeleteRoom: %v", err)
	}
	select {
	case <-sub.Done():
	default:
		t.Fatal("subscriber stream was not closed on delete")
	}
	if _, err := svc.State(ctx, id, "ana"); kindOf(t, err) != app.KindNotFound {
		t.Fatalf("deleted room state = %v, want not found", err)
	}
	if len(repo.rooms) != 0 {
		t.Fatalf("repository still has rooms: %+v", repo.rooms)
	}
	if err := svc.DeleteRoom(ctx, id, "ana"); kindOf(t, err) != app.KindNotFound {
		t.Fatalf("second delete = %v, want not found", err)
	}
}

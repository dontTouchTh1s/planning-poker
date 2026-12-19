package domain

import "testing"

func testRoom() *Room {
	rm := NewRoom("Sprint 42", "Checkout CTA", "fibonacci")
	rm.ID = "abcdefghijklmnop"
	ana := &Participant{ID: "aaaaaaaaaa", Name: "Ana", Vote: "8", TokenHash: "ana-hash"}
	ben := &Participant{ID: "bbbbbbbbbb", Name: "Ben", Vote: "5", TokenHash: "ben-hash"}
	rm.ModeratorID = ana.ID
	rm.AddParticipant(ana)
	rm.AddParticipant(ben)
	return rm
}

func TestRoomViewHidesUnrevealedVotes(t *testing.T) {
	rm := testRoom()
	rm.Revealed = false
	view := BuildView(rm, "ana-hash")
	if !view.IsModerator {
		t.Fatal("expected viewer to be moderator")
	}
	if view.VotedCount != 2 {
		t.Fatalf("voted count = %d, want 2", view.VotedCount)
	}
	for _, p := range view.Participants {
		switch p.Name {
		case "Ana":
			if p.Vote != "8" {
				t.Fatalf("own vote hidden: %+v", p)
			}
		case "Ben":
			if p.Vote != "" {
				t.Fatalf("other vote leaked before reveal: %+v", p)
			}
		}
	}
	if view.Stats != nil {
		t.Fatal("stats must not be exposed before reveal")
	}

	rm.Revealed = true
	view = BuildView(rm, "ana-hash")
	for _, p := range view.Participants {
		if p.Vote == "" {
			t.Fatalf("vote missing after reveal: %+v", p)
		}
	}
	if view.Stats == nil || view.Stats.Average != 6.5 {
		t.Fatalf("unexpected stats: %+v", view.Stats)
	}
}

func TestWeightedStatsAndWatchers(t *testing.T) {
	rm := testRoom()
	rm.Revealed = true
	ana := rm.Participants["aaaaaaaaaa"]
	ben := rm.Participants["bbbbbbbbbb"]
	ana.Weight = 3
	ben.Weight = 1

	view := BuildView(rm, "ana-hash")
	if view.Stats == nil {
		t.Fatal("missing stats")
	}
	if view.Stats.Average != 7.25 {
		t.Fatalf("weighted average = %v, want 7.25", view.Stats.Average)
	}
	if view.Stats.UnweightedAverage != 6.5 {
		t.Fatalf("unweighted average = %v, want 6.5", view.Stats.UnweightedAverage)
	}
	if view.VoterCount != 2 || view.WatcherCount != 0 {
		t.Fatalf("counts = voters %d watchers %d", view.VoterCount, view.WatcherCount)
	}
	for _, p := range view.Participants {
		if p.Weight != ana.Weight && p.Weight != ben.Weight {
			t.Fatalf("weight missing in view: %+v", p)
		}
	}

	ben.Role = RoleWatcher
	ben.Vote = ""
	view = BuildView(rm, "ben-hash")
	if !view.IsWatcher {
		t.Fatal("expected viewer to be flagged as watcher")
	}
	if view.VoterCount != 1 || view.WatcherCount != 1 || view.VotedCount != 1 {
		t.Fatalf("unexpected counts after watcher: %+v", view)
	}
	if view.Stats == nil || view.Stats.Average != 8 {
		t.Fatalf("watcher affected stats: %+v", view.Stats)
	}
}

func TestValidateVote(t *testing.T) {
	if err := ValidateVote("fibonacci", "8"); err != nil {
		t.Fatalf("valid card rejected: %v", err)
	}
	if err := ValidateVote("fibonacci", "9"); err == nil {
		t.Fatal("invalid card accepted")
	}
	if err := ValidateVote("hours", "-1"); err == nil {
		t.Fatal("negative numeric vote accepted")
	}
	if err := ValidateVote("hours", "3.5"); err != nil {
		t.Fatalf("valid numeric vote rejected: %v", err)
	}
}

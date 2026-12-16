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

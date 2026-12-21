package domain

import (
	"math"
	"testing"
	"time"
)

func TestStatsStdDevAndConfidence(t *testing.T) {
	room := NewRoom("R", "T", "fibonacci")
	a := &Participant{ID: "p1", Name: "Ana", Vote: "1", Weight: 1, TokenHash: "a"}
	b := &Participant{ID: "p2", Name: "Ben", Vote: "2", Weight: 1, TokenHash: "b"}
	c := &Participant{ID: "p3", Name: "Cat", Vote: "3", Weight: 1, TokenHash: "c"}
	room.AddParticipant(a)
	room.AddParticipant(b)
	room.AddParticipant(c)
	st := computeStats(room)
	if st == nil {
		t.Fatal("expected stats")
	}
	wantStdDev := math.Sqrt(2.0 / 3.0)
	if math.Abs(st.StdDev-math.Round(wantStdDev*100)/100) > 1e-9 {
		t.Fatalf("stdDev = %v, want %v", st.StdDev, wantStdDev)
	}
	wantConfidence := math.Round((1-wantStdDev/2)*100) / 100
	if st.Confidence != wantConfidence {
		t.Fatalf("confidence = %v, want %v", st.Confidence, wantConfidence)
	}
}

func TestStatsConfidenceEdgeCases(t *testing.T) {
	room := NewRoom("R", "T", "fibonacci")
	room.AddParticipant(&Participant{ID: "p1", Name: "Ana", Vote: "5", Weight: 1, TokenHash: "a"})
	st := computeStats(room)
	if st == nil || st.Confidence != 1 {
		t.Fatalf("single vote confidence = %+v, want 1", st)
	}

	room = NewRoom("R", "T", "fibonacci")
	room.AddParticipant(&Participant{ID: "p1", Name: "Ana", Vote: "0", Weight: 1, TokenHash: "a"})
	room.AddParticipant(&Participant{ID: "p2", Name: "Ben", Vote: "0", Weight: 1, TokenHash: "b"})
	st = computeStats(room)
	if st == nil || st.Confidence != 1 || st.StdDev != 0 {
		t.Fatalf("zero votes confidence = %+v, want 1/0", st)
	}

	room = NewRoom("R", "T", "fibonacci")
	room.AddParticipant(&Participant{ID: "p1", Name: "Ana", Vote: "1", Weight: 1, TokenHash: "a"})
	room.AddParticipant(&Participant{ID: "p2", Name: "Ben", Vote: "13", Weight: 1, TokenHash: "b"})
	st = computeStats(room)
	if st == nil || st.Confidence < 0 || st.Confidence > 1 {
		t.Fatalf("confidence out of range: %+v", st)
	}
}

func TestSnapshotRoundAndHistoryCap(t *testing.T) {
	room := NewRoom("R", "Architecture", "fibonacci")
	ana := &Participant{ID: "p1", Name: "Ana", Vote: "8", Weight: 2, TokenHash: "a"}
	ben := &Participant{ID: "p2", Name: "Ben", Role: RoleWatcher, TokenHash: "b"}
	cat := &Participant{ID: "p3", Name: "Cat", Weight: 1, TokenHash: "c"}
	room.ModeratorID = "p1"
	room.AddParticipant(ana)
	room.AddParticipant(ben)
	room.AddParticipant(cat)
	room.Revealed = true
	now := time.Now().UTC().Truncate(time.Second)
	round := room.SnapshotRound(now)
	if round.Topic != "Architecture" || round.DeckName != "Fibonacci" || !round.Revealed || !round.At.Equal(now) {
		t.Fatalf("round metadata: %+v", round)
	}
	if len(round.Votes) != 1 || round.Votes[0].Name != "Ana" || round.Votes[0].Vote != "8" || round.Votes[0].Weight != 2 {
		t.Fatalf("round votes: %+v", round.Votes)
	}
	if round.Stats == nil || round.Stats.Average != 8 {
		t.Fatalf("round stats: %+v", round.Stats)
	}
	for i := 0; i < MaxHistory+5; i++ {
		room.AppendHistory(round)
	}
	if len(room.History) != MaxHistory {
		t.Fatalf("history len = %d, want %d", len(room.History), MaxHistory)
	}
}

func TestNextModeratorAndRemoval(t *testing.T) {
	room := NewRoom("R", "T", "fibonacci")
	watcher := &Participant{ID: "p1", Name: "Watcher", Role: RoleWatcher, TokenHash: "w"}
	voter := &Participant{ID: "p2", Name: "Voter", TokenHash: "v"}
	room.AddParticipant(watcher)
	room.AddParticipant(voter)
	if got := room.NextModeratorID(""); got != "p2" {
		t.Fatalf("NextModeratorID = %q, want voter p2", got)
	}
	if got := room.NextModeratorID("p2"); got != "p1" {
		t.Fatalf("NextModeratorID fallback = %q, want watcher p1", got)
	}
	if !room.SetModerator("p1") {
		t.Fatal("SetModerator failed")
	}
	if room.Participants["p1"].Role != RoleVoter || room.ModeratorID != "p1" {
		t.Fatalf("watcher was not promoted: %+v", room.Participants["p1"])
	}
	removed := room.RemoveParticipant("p1")
	if removed == nil || room.Participants["p1"] != nil || room.ByToken["w"] != nil {
		t.Fatalf("participant not fully removed: %+v", room.Participants)
	}
	for _, id := range room.Order {
		if id == "p1" {
			t.Fatal("removed participant still in order")
		}
	}
}

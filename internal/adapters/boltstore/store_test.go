package boltstore

import (
	"context"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"

	"planningpoker/internal/adapters/system"
	"planningpoker/internal/domain"
	"planningpoker/internal/platform"
)

func testRoom() *domain.Room {
	rm := domain.NewRoom("Sprint 42", "Checkout CTA", "fibonacci")
	rm.ID = platform.RandomString(16)
	rm.LastActivity = time.Now().UTC().Truncate(time.Millisecond)
	ana := &domain.Participant{ID: platform.RandomString(10), Name: "Ana", Vote: "8", TokenHash: platform.HashToken("ana-token")}
	ben := &domain.Participant{ID: platform.RandomString(10), Name: "Ben", Vote: "5", TokenHash: platform.HashToken("ben-token")}
	rm.ModeratorID = ana.ID
	rm.AddParticipant(ana)
	rm.AddParticipant(ben)
	return rm
}

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rooms.db")
	st, err := Open(path, system.IDGenerator{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	rm := testRoom()
	rm.Revealed = true
	if err := st.Save(context.Background(), rm); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := Open(path, system.IDGenerator{})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	rooms, err := reopened.Load(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(rooms) != 1 {
		t.Fatalf("got %d rooms, want 1", len(rooms))
	}
	got := rooms[0]
	if got.ID != rm.ID || got.Name != rm.Name || got.Topic != rm.Topic || got.Deck != rm.Deck {
		t.Fatalf("room metadata mismatch: %+v", got)
	}
	if !got.Revealed {
		t.Fatal("revealed state was not persisted")
	}
	if got.ModeratorID != rm.ModeratorID {
		t.Fatalf("moderator id mismatch: got %q want %q", got.ModeratorID, rm.ModeratorID)
	}
	if len(got.Participants) != 2 || len(got.Order) != 2 {
		t.Fatalf("participant mismatch: %+v", got.Participants)
	}
	for _, original := range rm.Participants {
		loaded := got.Participants[original.ID]
		if loaded == nil {
			t.Fatalf("participant %q missing after reload", original.ID)
		}
		if loaded.Name != original.Name || loaded.Vote != original.Vote || loaded.TokenHash != original.TokenHash {
			t.Fatalf("participant mismatch: got %+v want %+v", loaded, original)
		}
		if got.ByToken[loaded.TokenHash] != loaded {
			t.Fatalf("token index not rebuilt for %q", loaded.Name)
		}
	}
}

func TestStoreRoundTripsWeightsAndRoles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rooms.db")
	st, err := Open(path, system.IDGenerator{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	rm := testRoom()
	for _, p := range rm.Participants {
		if p.Name == "Ana" {
			p.Weight = 3.5
		} else {
			p.Role = domain.RoleWatcher
			p.Vote = ""
			p.Weight = 2
		}
	}
	if err := st.Save(context.Background(), rm); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	reopened, err := Open(path, system.IDGenerator{})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	rooms, err := reopened.Load(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(rooms) != 1 {
		t.Fatalf("got %d rooms, want 1", len(rooms))
	}
	for _, p := range rooms[0].Participants {
		switch p.Name {
		case "Ana":
			if p.Weight != 3.5 || p.Role != domain.RoleVoter {
				t.Fatalf("Ana mismatch: %+v", p)
			}
		case "Ben":
			if p.Weight != 2 || p.Role != domain.RoleWatcher || p.Vote != "" {
				t.Fatalf("Ben mismatch: %+v", p)
			}
		}
	}
}

func TestDecodeLegacyV1RecordDefaultsWeightsAndRoles(t *testing.T) {
	st := &Store{ids: system.IDGenerator{}}
	record := persistedRoom{
		Version:      1,
		ID:           platform.RandomString(16),
		Name:         "Room",
		Topic:        "Topic",
		Deck:         "fibonacci",
		ModeratorID:  "missing",
		LastActivity: time.Now(),
		Participants: []persistedParticipant{
			{ID: platform.RandomString(10), Name: "Ana", Vote: "8", TokenHash: platform.HashToken("ana")},
		},
	}
	room, expired := st.toDomain(&record, time.Now())
	if room == nil || expired {
		t.Fatalf("legacy room rejected")
	}
	p := room.Participants[room.ModeratorID]
	if p == nil {
		t.Fatal("participant missing")
	}
	if p.Weight != domain.DefaultWeight || p.Role != domain.RoleVoter {
		t.Fatalf("legacy defaults missing: %+v", p)
	}
}

func TestStorePrunesExpiredRooms(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rooms.db")
	st, err := Open(path, system.IDGenerator{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	rm := testRoom()
	rm.LastActivity = time.Now().Add(-domain.RoomExpiry - time.Minute)
	if err := st.Save(context.Background(), rm); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := Open(path, system.IDGenerator{})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	rooms, err := reopened.Load(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(rooms) != 0 {
		t.Fatalf("expired room was loaded: %+v", rooms)
	}
	err = reopened.db.View(func(tx *bolt.Tx) error {
		if bucket := tx.Bucket(roomsBucket); bucket != nil && bucket.Get([]byte(rm.ID)) != nil {
			t.Fatal("expired room still present in database")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("inspect database: %v", err)
	}
}

func TestStoreSkipsCorruptRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rooms.db")
	st, err := Open(path, system.IDGenerator{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	rm := testRoom()
	if err := st.Save(context.Background(), rm); err != nil {
		t.Fatalf("Save: %v", err)
	}
	err = st.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(roomsBucket).Put([]byte("broken"), []byte("{not json"))
	})
	if err != nil {
		t.Fatalf("write corrupt record: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := Open(path, system.IDGenerator{})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	rooms, err := reopened.Load(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(rooms) != 1 || rooms[0].ID != rm.ID {
		t.Fatalf("unexpected rooms: %+v", rooms)
	}
	err = reopened.db.View(func(tx *bolt.Tx) error {
		if tx.Bucket(roomsBucket).Get([]byte("broken")) != nil {
			t.Fatal("corrupt record was not removed")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("inspect database: %v", err)
	}
}

func TestPersistedRoomRepairsBadData(t *testing.T) {
	now := time.Now()
	record := persistedRoom{
		Version:      schemaVersion,
		ID:           platform.RandomString(16),
		Name:         "  Room   ",
		Topic:        "",
		Deck:         "not-a-deck",
		ModeratorID:  "missing",
		LastActivity: now,
		Participants: []persistedParticipant{
			{ID: "bad", Name: "", Vote: "999", TokenHash: platform.HashToken("first")},
			{ID: platform.RandomString(10), Name: "Duplicate", Vote: "3", TokenHash: platform.HashToken("first")},
			{ID: platform.RandomString(10), Name: "Ben", Vote: "5", TokenHash: platform.HashToken("second")},
		},
	}
	st := &Store{ids: system.IDGenerator{}}
	room, expired := st.toDomain(&record, now)
	if room == nil {
		t.Fatal("room was rejected")
	}
	if expired {
		t.Fatal("fresh room reported as expired")
	}
	if room.Name != "Room" {
		t.Fatalf("name not sanitized: %q", room.Name)
	}
	if room.Topic != "First topic" {
		t.Fatalf("topic default missing: %q", room.Topic)
	}
	if room.Deck != domain.DefaultDeck {
		t.Fatalf("deck fallback failed: %q", room.Deck)
	}
	if len(room.Participants) != 2 {
		t.Fatalf("duplicate token was not dropped: %+v", room.Participants)
	}
	if room.Participants[room.ModeratorID] == nil {
		t.Fatal("moderator was not repaired")
	}
	for _, p := range room.Participants {
		switch p.Name {
		case "Anonymous":
			if p.Vote != "" {
				t.Fatalf("invalid vote kept: %q", p.Vote)
			}
		case "Ben":
			if p.Vote != "5" {
				t.Fatalf("valid vote lost: %q", p.Vote)
			}
		}
	}
}

func TestStoreRoundTripsLifecycleFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rooms.db")
	st, err := Open(path, system.IDGenerator{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	rm := testRoom()
	rm.Locked = true
	rm.PasscodeHash = "passhash1234567890abcd"
	rm.RecoveryHash = "recoveryhash1234567890abcd"
	rm.Queue = []string{"Topic two", "Topic three"}
	rm.TimerEndsAt = time.Now().UTC().Add(90 * time.Second).Truncate(time.Millisecond)
	rm.AppendHistory(domain.RoundResult{
		Topic:    "Checkout CTA",
		Deck:     "fibonacci",
		DeckName: "Fibonacci",
		Revealed: true,
		Votes: []domain.RoundVote{
			{ParticipantID: "p1", Name: "Ana", Vote: "8", Weight: 1},
			{ParticipantID: "p2", Name: "Ben", Vote: "5", Weight: 2},
		},
		Stats: &domain.Stats{Average: 6, UnweightedAverage: 6, Min: 5, Max: 8, Count: 2, WeightSum: 3, StdDev: 1.5, Confidence: 0.75},
		At:    time.Now().UTC().Truncate(time.Millisecond),
	})
	if err := st.Save(context.Background(), rm); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	reopened, err := Open(path, system.IDGenerator{})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	rooms, err := reopened.Load(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(rooms) != 1 {
		t.Fatalf("got %d rooms, want 1", len(rooms))
	}
	got := rooms[0]
	if !got.Locked || got.PasscodeHash != rm.PasscodeHash || got.RecoveryHash != rm.RecoveryHash {
		t.Fatalf("lifecycle fields mismatch: %+v", got)
	}
	if len(got.Queue) != 2 || got.Queue[0] != "Topic two" || got.Queue[1] != "Topic three" {
		t.Fatalf("queue mismatch: %+v", got.Queue)
	}
	if !got.TimerEndsAt.Equal(rm.TimerEndsAt) {
		t.Fatalf("timer mismatch: got %v want %v", got.TimerEndsAt, rm.TimerEndsAt)
	}
	if len(got.History) != 1 {
		t.Fatalf("history len = %d, want 1", len(got.History))
	}
	round := got.History[0]
	if round.Topic != rm.History[0].Topic || round.DeckName != "Fibonacci" || len(round.Votes) != 2 || round.Stats == nil || round.Stats.Confidence != 0.75 {
		t.Fatalf("history round mismatch: %+v", round)
	}
}

func TestStoreSanitizesLifecycleDataOnLoad(t *testing.T) {
	st := &Store{ids: system.IDGenerator{}}
	now := time.Now().UTC()
	record := persistedRoom{
		Version:      schemaVersion,
		ID:           platform.RandomString(16),
		Name:         "Room",
		Topic:        "Topic",
		Deck:         "fibonacci",
		ModeratorID:  "missing",
		PasscodeHash: "not a valid hash!",
		RecoveryHash: "short",
		TimerEndsAt:  now.Add(24 * time.Hour),
		LastActivity: now,
		Participants: []persistedParticipant{
			{ID: platform.RandomString(10), Name: "Ana", TokenHash: platform.HashToken("ana")},
		},
	}
	for i := 0; i < domain.MaxQueue+5; i++ {
		record.Queue = append(record.Queue, "  Topic  "+strconv.Itoa(i))
	}
	for i := 0; i < domain.MaxHistory+5; i++ {
		record.History = append(record.History, domain.RoundResult{
			Topic:    "  Old topic  ",
			Deck:     "bogus",
			DeckName: "Bogus",
			Revealed: true,
			Votes: []domain.RoundVote{
				{ParticipantID: "x", Name: "", Vote: "8", Weight: 99},
				{ParticipantID: "y", Name: "Ben", Vote: "not-a-vote", Weight: 1},
			},
			At: now,
		})
	}
	room, expired := st.toDomain(&record, now)
	if room == nil || expired {
		t.Fatal("room rejected")
	}
	if room.PasscodeHash != "" || room.RecoveryHash != "" {
		t.Fatalf("invalid hashes accepted: %q %q", room.PasscodeHash, room.RecoveryHash)
	}
	if !room.TimerEndsAt.After(now) || room.TimerEndsAt.After(now.Add(time.Duration(domain.MaxTimerSeconds)*time.Second)) {
		t.Fatalf("timer not clamped: %v", room.TimerEndsAt)
	}
	if len(room.Queue) != domain.MaxQueue || room.Queue[0] != "Topic 0" {
		t.Fatalf("queue not sanitized/capped: len=%d first=%q", len(room.Queue), room.Queue[0])
	}
	if len(room.History) != domain.MaxHistory {
		t.Fatalf("history len = %d, want %d", len(room.History), domain.MaxHistory)
	}
	round := room.History[0]
	if round.Topic != "Old topic" || round.Deck != domain.DefaultDeck || round.DeckName != "Fibonacci" {
		t.Fatalf("round not sanitized: %+v", round)
	}
	if len(round.Votes) != 1 || round.Votes[0].Name != "Anonymous" || round.Votes[0].Weight != domain.MaxWeight {
		t.Fatalf("round votes not sanitized: %+v", round.Votes)
	}
}

func TestStoreDropsExpiredTimer(t *testing.T) {
	st := &Store{ids: system.IDGenerator{}}
	now := time.Now().UTC()
	record := persistedRoom{
		Version:      schemaVersion,
		ID:           platform.RandomString(16),
		Name:         "Room",
		Topic:        "Topic",
		Deck:         "fibonacci",
		ModeratorID:  "missing",
		TimerEndsAt:  now.Add(-time.Minute),
		LastActivity: now,
		Participants: []persistedParticipant{
			{ID: platform.RandomString(10), Name: "Ana", TokenHash: platform.HashToken("ana")},
		},
	}
	room, _ := st.toDomain(&record, now)
	if room == nil || !room.TimerEndsAt.IsZero() {
		t.Fatalf("expired timer kept: %v", room.TimerEndsAt)
	}
}

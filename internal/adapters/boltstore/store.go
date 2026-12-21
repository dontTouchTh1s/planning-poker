// Package boltstore is the driven adapter that persists room aggregates in a
// bbolt database.
package boltstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	bolt "go.etcd.io/bbolt"

	"planningpoker/internal/domain"
	"planningpoker/internal/platform"
	"planningpoker/internal/ports"
)

const schemaVersion = 3

var (
	roomsBucket = []byte("rooms")
	metaBucket  = []byte("meta")
	schemaKey   = []byte("schema")
)

type persistedParticipant struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Vote      string  `json:"vote,omitempty"`
	Weight    float64 `json:"weight,omitempty"`
	Role      string  `json:"role,omitempty"`
	TokenHash string  `json:"tokenHash"`
}

type persistedRoom struct {
	Version      int                    `json:"version"`
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	Topic        string                 `json:"topic"`
	Deck         string                 `json:"deck"`
	Revealed     bool                   `json:"revealed"`
	Locked       bool                   `json:"locked,omitempty"`
	PasscodeHash string                 `json:"passcodeHash,omitempty"`
	RecoveryHash string                 `json:"recoveryHash,omitempty"`
	ModeratorID  string                 `json:"moderatorId"`
	Participants []persistedParticipant `json:"participants"`
	Queue        []string               `json:"queue,omitempty"`
	History      []domain.RoundResult   `json:"history,omitempty"`
	TimerEndsAt  time.Time              `json:"timerEndsAt,omitempty"`
	LastActivity time.Time              `json:"lastActivity"`
}

// Store implements ports.RoomRepository on top of bbolt.
type Store struct {
	db  *bolt.DB
	ids ports.IDGenerator
}

// Open creates or opens the bolt database at dbPath.
func Open(dbPath string, ids ports.IDGenerator) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	db, err := bolt.Open(dbPath, 0o600, &bolt.Options{
		Timeout:         2 * time.Second,
		InitialMmapSize: 1 << 20,
	})
	if err != nil {
		return nil, err
	}
	db.MaxBatchDelay = 5 * time.Millisecond
	err = db.Update(func(tx *bolt.Tx) error {
		if _, err := tx.CreateBucketIfNotExists(roomsBucket); err != nil {
			return err
		}
		meta, err := tx.CreateBucketIfNotExists(metaBucket)
		if err != nil {
			return err
		}
		raw := meta.Get(schemaKey)
		if raw == nil {
			return meta.Put(schemaKey, []byte(strconv.Itoa(schemaVersion)))
		}
		version, err := strconv.Atoi(string(raw))
		if err != nil || version < 1 || version > schemaVersion {
			return fmt.Errorf("unsupported database schema %q (expected 1..%d)", raw, schemaVersion)
		}
		if version < schemaVersion {
			if err := meta.Put(schemaKey, []byte(strconv.Itoa(schemaVersion))); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, ids: ids}, nil
}

// Close releases the database handle.
func (s *Store) Close() error {
	return s.db.Close()
}

// Ping reports whether the database is open and readable.
func (s *Store) Ping(_ context.Context) error {
	return s.db.View(func(*bolt.Tx) error { return nil })
}

// Save persists the current state of room.
func (s *Store) Save(_ context.Context, room *domain.Room) error {
	record := snapshot(room)
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return s.db.Batch(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(roomsBucket)
		if bucket == nil {
			return errors.New("rooms bucket missing")
		}
		return bucket.Put([]byte(record.ID), data)
	})
}

// Delete removes the given room records.
func (s *Store) Delete(_ context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	return s.db.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(roomsBucket)
		if bucket == nil {
			return errors.New("rooms bucket missing")
		}
		for _, id := range ids {
			if err := bucket.Delete([]byte(id)); err != nil {
				return err
			}
		}
		return nil
	})
}

// Load returns all non-expired rooms, pruning corrupt and stale records.
func (s *Store) Load(_ context.Context, now time.Time) ([]*domain.Room, error) {
	var rooms []*domain.Room
	var stale []string
	err := s.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(roomsBucket)
		if bucket == nil {
			return errors.New("rooms bucket missing")
		}
		return bucket.ForEach(func(key, value []byte) error {
			if value == nil {
				return nil
			}
			record, err := decodePersistedRoom(key, value)
			if err != nil {
				slog.Warn("skipping unreadable room", "room", string(key), "error", err)
				stale = append(stale, string(key))
				return nil
			}
			room, expired := s.toDomain(record, now)
			if room == nil || expired {
				stale = append(stale, string(key))
				return nil
			}
			rooms = append(rooms, room)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	if len(stale) > 0 {
		if err := s.Delete(context.Background(), stale); err != nil {
			slog.Warn("could not remove stale room records", "count", len(stale), "error", err)
		}
	}
	return rooms, nil
}

func decodePersistedRoom(key, data []byte) (*persistedRoom, error) {
	var record persistedRoom
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, err
	}
	if record.Version < 1 || record.Version > schemaVersion {
		return nil, fmt.Errorf("unsupported room schema %d", record.Version)
	}
	if record.ID == "" {
		record.ID = string(key)
	}
	if record.ID != string(key) {
		return nil, errors.New("room id does not match storage key")
	}
	return &record, nil
}

func snapshot(room *domain.Room) persistedRoom {
	participants := make([]persistedParticipant, 0, len(room.Order))
	for _, id := range room.Order {
		p := room.Participants[id]
		if p == nil {
			continue
		}
		participants = append(participants, persistedParticipant{
			ID:        p.ID,
			Name:      p.Name,
			Vote:      p.Vote,
			Weight:    domain.NormalizeWeight(p.Weight),
			Role:      string(domain.NormalizeRole(string(p.Role))),
			TokenHash: p.TokenHash,
		})
	}
	return persistedRoom{
		Version:      schemaVersion,
		ID:           room.ID,
		Name:         room.Name,
		Topic:        room.Topic,
		Deck:         room.Deck,
		Revealed:     room.Revealed,
		Locked:       room.Locked,
		PasscodeHash: room.PasscodeHash,
		RecoveryHash: room.RecoveryHash,
		ModeratorID:  room.ModeratorID,
		Participants: participants,
		Queue:        append([]string(nil), room.Queue...),
		History:      append([]domain.RoundResult(nil), room.History...),
		TimerEndsAt:  room.TimerEndsAt,
		LastActivity: room.LastActivity,
	}
}

func (s *Store) toDomain(record *persistedRoom, now time.Time) (*domain.Room, bool) {
	if !domain.ValidRoomID(record.ID) {
		return nil, false
	}
	deckID := domain.NormalizeDeckID(record.Deck)
	name := domain.SanitizeText(record.Name, 60)
	if name == "" {
		name = "My team"
	}
	topic := domain.SanitizeText(record.Topic, 120)
	if topic == "" {
		topic = "First topic"
	}
	lastActivity := record.LastActivity
	if lastActivity.IsZero() || lastActivity.After(now) {
		lastActivity = now
	}
	room := domain.NewRoom(name, topic, deckID)
	room.ID = record.ID
	room.Revealed = record.Revealed
	room.Locked = record.Locked
	room.PasscodeHash = sanitizeHash(record.PasscodeHash)
	room.RecoveryHash = sanitizeHash(record.RecoveryHash)
	room.LastActivity = lastActivity
	if record.TimerEndsAt.After(now) {
		maxEnd := now.Add(time.Duration(domain.MaxTimerSeconds) * time.Second)
		if record.TimerEndsAt.After(maxEnd) {
			room.TimerEndsAt = maxEnd
		} else {
			room.TimerEndsAt = record.TimerEndsAt
		}
	}
	for _, raw := range record.Queue {
		if len(room.Queue) >= domain.MaxQueue {
			break
		}
		if t := domain.SanitizeText(raw, 120); t != "" {
			room.Queue = append(room.Queue, t)
		}
	}
	for _, saved := range record.History {
		if len(room.History) >= domain.MaxHistory {
			break
		}
		round := sanitizeRound(saved)
		room.History = append(room.History, round)
	}

	for _, saved := range record.Participants {
		if len(room.Order) >= domain.MaxParticipants {
			break
		}
		if !platform.ValidToken(saved.TokenHash) || room.ByToken[saved.TokenHash] != nil {
			continue
		}
		id := saved.ID
		if !domain.ValidParticipantID(id) || room.Participants[id] != nil {
			for {
				id = s.ids.NewParticipantID()
				if room.Participants[id] == nil {
					break
				}
			}
		}
		vote := saved.Vote
		if vote != "" {
			if err := domain.ValidateVote(deckID, vote); err != nil {
				vote = ""
			}
		}
		pname := domain.SanitizeText(saved.Name, 40)
		if pname == "" {
			pname = "Anonymous"
		}
		role := domain.NormalizeRole(saved.Role)
		if id == record.ModeratorID && role == domain.RoleWatcher {
			role = domain.RoleVoter
		}
		if role == domain.RoleWatcher {
			vote = ""
		}
		room.AddParticipant(&domain.Participant{
			ID:        id,
			Name:      pname,
			Vote:      vote,
			Weight:    domain.NormalizeWeight(saved.Weight),
			Role:      role,
			TokenHash: saved.TokenHash,
		})
	}
	if len(room.Order) == 0 {
		return nil, false
	}
	room.ModeratorID = record.ModeratorID
	if room.Participants[room.ModeratorID] == nil {
		room.ModeratorID = room.Order[0]
	}
	return room, now.Sub(room.LastActivity) > domain.RoomExpiry
}
func sanitizeHash(hash string) string {
	if len(hash) < 20 || len(hash) > 128 {
		return ""
	}
	for _, r := range hash {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return ""
		}
	}
	return hash
}

func sanitizeRound(saved domain.RoundResult) domain.RoundResult {
	round := domain.RoundResult{
		Topic:    domain.SanitizeText(saved.Topic, 120),
		Deck:     domain.NormalizeDeckID(saved.Deck),
		Revealed: saved.Revealed,
		At:       saved.At,
	}
	if round.Topic == "" {
		round.Topic = "Untitled topic"
	}
	if deck, ok := domain.Decks[round.Deck]; ok {
		round.DeckName = deck.Name
	}
	if round.At.IsZero() {
		round.At = time.Now().UTC()
	}
	for _, vote := range saved.Votes {
		if len(round.Votes) >= domain.MaxParticipants {
			break
		}
		name := domain.SanitizeText(vote.Name, 40)
		if name == "" {
			name = "Anonymous"
		}
		if err := domain.ValidateVote(round.Deck, vote.Vote); err != nil {
			continue
		}
		round.Votes = append(round.Votes, domain.RoundVote{
			ParticipantID: vote.ParticipantID,
			Name:          name,
			Vote:          vote.Vote,
			Weight:        domain.NormalizeWeight(vote.Weight),
		})
	}
	if saved.Stats != nil {
		stats := *saved.Stats
		round.Stats = &stats
	}
	return round
}

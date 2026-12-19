// Package app implements the application use cases. It depends only on the
// domain model and on the outbound ports, never on a concrete transport or
// storage technology.
package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"planningpoker/internal/domain"
	"planningpoker/internal/ports"
)

const (
	maxRooms       = 10000
	maxSubscribers = 64
)

// Service coordinates room use cases over an in-memory registry, persisting
// aggregates through the repository port.
type Service struct {
	clock ports.Clock
	ids   ports.IDGenerator
	repo  ports.RoomRepository

	mu    sync.RWMutex
	rooms map[string]*roomState
}

// roomState couples a domain room with the process-local concerns (mutex,
// live subscribers, lifecycle flag) that the pure domain must not know about.
type roomState struct {
	room   *domain.Room
	mu     sync.Mutex
	subs   map[chan []byte]string
	closed bool
}

func newRoomState(room *domain.Room) *roomState {
	return &roomState{room: room, subs: map[chan []byte]string{}}
}

// NewService wires the application core to its outbound ports.
func NewService(clock ports.Clock, ids ports.IDGenerator, repo ports.RoomRepository) *Service {
	return &Service{
		clock: clock,
		ids:   ids,
		repo:  repo,
		rooms: map[string]*roomState{},
	}
}

// Load hydrates the in-memory registry from the repository.
func (s *Service) Load(ctx context.Context) (int, error) {
	rooms, err := s.repo.Load(ctx, s.clock.Now())
	if err != nil {
		return 0, err
	}
	s.mu.Lock()
	for _, room := range rooms {
		s.rooms[room.ID] = newRoomState(room)
	}
	n := len(s.rooms)
	s.mu.Unlock()
	return n, nil
}

// CreateRoomInput carries the parameters for a new room.
type CreateRoomInput struct {
	Name       string
	RoomName   string
	Topic      string
	Deck       string
	ViewerHash string
}

// CreateRoom starts a session and seats the creator as facilitator.
func (s *Service) CreateRoom(ctx context.Context, in CreateRoomInput) (string, error) {
	deckID := domain.NormalizeDeckID(in.Deck)
	roomName := domain.SanitizeText(in.RoomName, 60)
	if roomName == "" {
		roomName = "My team"
	}
	topic := domain.SanitizeText(in.Topic, 120)
	if topic == "" {
		topic = "First topic"
	}

	room := domain.NewRoom(roomName, topic, deckID)
	moderator := &domain.Participant{
		ID:        s.ids.NewParticipantID(),
		Name:      domain.CleanName(in.Name),
		TokenHash: in.ViewerHash,
	}
	room.ModeratorID = moderator.ID
	room.AddParticipant(moderator)
	room.Touch(s.clock.Now())

	s.mu.Lock()
	if len(s.rooms) >= maxRooms {
		s.mu.Unlock()
		return "", capacity("server is at capacity, try again later")
	}
	for {
		id := s.ids.NewRoomID()
		if s.rooms[id] == nil {
			room.ID = id
			break
		}
	}
	rs := newRoomState(room)
	rs.closed = true
	s.rooms[room.ID] = rs
	s.mu.Unlock()

	rs.mu.Lock()
	err := s.repo.Save(ctx, room)
	if err == nil {
		rs.closed = false
	}
	rs.mu.Unlock()
	if err != nil {
		s.mu.Lock()
		delete(s.rooms, room.ID)
		s.mu.Unlock()
		log.Printf("saving new room %s: %v", room.ID, err)
		return "", internalErr("could not save the room", err)
	}
	return room.ID, nil
}

// Join seats the viewer as a voter, creating or renaming their record.
func (s *Service) Join(ctx context.Context, roomID, viewerHash, name string) error {
	return s.JoinWithRole(ctx, roomID, viewerHash, name, string(domain.RoleVoter))
}

// JoinWithRole seats the viewer as a voter or watcher, creating or updating
// their participant record. Joining as a watcher clears any existing vote.
func (s *Service) JoinWithRole(ctx context.Context, roomID, viewerHash, name, roleValue string) error {
	rs := s.getRoom(roomID)
	if rs == nil {
		return notFound("room not found")
	}
	name = domain.CleanName(name)
	if roleValue != "" && roleValue != string(domain.RoleVoter) && roleValue != string(domain.RoleWatcher) {
		return invalid("role must be voter or watcher")
	}
	role := domain.NormalizeRole(roleValue)

	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return notFound("room not found")
	}
	if p := rs.room.ParticipantByToken(viewerHash); p != nil {
		if name != "" {
			p.Name = name
		}
		if p.Role != role {
			if p.ID == rs.room.ModeratorID && role == domain.RoleWatcher {
				return invalid("the facilitator must remain a voter")
			}
			if p.Vote != "" {
				rs.room.Revealed = false
			}
			p.Role = role
			if p.IsWatcher() {
				p.Vote = ""
			}
		}
	} else {
		if len(rs.room.Participants) >= domain.MaxParticipants {
			return conflict(fmt.Sprintf("this room is full (%d players max)", domain.MaxParticipants))
		}
		rs.room.AddParticipant(&domain.Participant{
			ID:        s.ids.NewParticipantID(),
			Name:      name,
			Role:      role,
			TokenHash: viewerHash,
		})
	}
	rs.room.Touch(s.clock.Now())
	if err := s.repo.Save(ctx, rs.room); err != nil {
		log.Printf("saving room %s after join: %v", rs.room.ID, err)
		return internalErr("could not save the room state", err)
	}
	rs.broadcast()
	return nil
}

// Vote records (or clears) the viewer's vote.
func (s *Service) Vote(ctx context.Context, roomID, viewerHash, value string) error {
	rs := s.getRoom(roomID)
	if rs == nil {
		return notFound("room not found")
	}
	val := strings.TrimSpace(value)

	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return notFound("room not found")
	}
	p := rs.room.ParticipantByToken(viewerHash)
	if p == nil {
		return forbidden("join the room before voting")
	}
	if p.IsWatcher() {
		return forbidden("watchers cannot vote")
	}
	if val != "" {
		if err := domain.ValidateVote(rs.room.Deck, val); err != nil {
			return invalid(err.Error())
		}
	}
	if rs.room.Revealed && val != p.Vote {
		rs.room.Revealed = false
	}
	p.Vote = val
	rs.room.Touch(s.clock.Now())
	if err := s.repo.Save(ctx, rs.room); err != nil {
		log.Printf("saving room %s after vote: %v", rs.room.ID, err)
		return internalErr("could not save the room state", err)
	}
	rs.broadcast()
	return nil
}

// Reveal exposes all votes.
func (s *Service) Reveal(ctx context.Context, roomID, viewerHash string) error {
	return s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) {
		room.Revealed = true
	})
}

// Reset clears all votes and hides the results.
func (s *Service) Reset(ctx context.Context, roomID, viewerHash string) error {
	return s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) {
		room.ClearVotes()
		room.Revealed = false
	})
}

// SetTopic updates the topic and voting scale, clearing votes.
func (s *Service) SetTopic(ctx context.Context, roomID, viewerHash, topic, deckID string) error {
	topic = domain.SanitizeText(topic, 120)
	if topic == "" {
		return invalid("topic is required")
	}
	if _, ok := domain.LookupDeck(deckID); !ok {
		return invalid("unknown voting scale")
	}
	return s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) {
		room.Topic = topic
		room.Deck = deckID
		room.ClearVotes()
		room.ResetWeights()
		room.Revealed = false
	})
}

// SetParticipant updates a participant's vote weight and/or role. Only the
// facilitator may call it. A nil field leaves the existing value unchanged.
func (s *Service) SetParticipant(ctx context.Context, roomID, viewerHash, participantID string, weight *float64, roleValue *string) error {
	if participantID == "" || !domain.ValidParticipantID(participantID) {
		return invalid("unknown participant")
	}
	if weight != nil {
		if err := domain.ValidateWeight(*weight); err != nil {
			return invalid(err.Error())
		}
	}
	var role domain.Role
	if roleValue != nil {
		if *roleValue != string(domain.RoleVoter) && *roleValue != string(domain.RoleWatcher) {
			return invalid("role must be voter or watcher")
		}
		role = domain.Role(*roleValue)
	}

	rs := s.getRoom(roomID)
	if rs == nil {
		return notFound("room not found")
	}

	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return notFound("room not found")
	}
	if !rs.room.IsModerator(viewerHash) {
		return forbidden("only the facilitator can do that")
	}
	p := rs.room.Participants[participantID]
	if p == nil {
		return notFound("participant not found")
	}
	if roleValue != nil && p.ID == rs.room.ModeratorID && role == domain.RoleWatcher {
		return invalid("the facilitator must remain a voter")
	}
	if weight != nil {
		p.Weight = domain.NormalizeWeight(*weight)
	}
	if roleValue != nil {
		if p.Role != role {
			if p.Vote != "" {
				rs.room.Revealed = false
			}
			p.Role = role
			if p.IsWatcher() {
				p.Vote = ""
			}
		}
	}
	rs.room.Touch(s.clock.Now())
	if err := s.repo.Save(ctx, rs.room); err != nil {
		log.Printf("saving room %s after participant update: %v", rs.room.ID, err)
		return internalErr("could not save the room state", err)
	}
	rs.broadcast()
	return nil
}

// Rename changes the room name.
func (s *Service) Rename(ctx context.Context, roomID, viewerHash, name string) error {
	name = domain.SanitizeText(name, 60)
	if name == "" {
		return invalid("room name is required")
	}
	return s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) {
		room.Name = name
	})
}

func (s *Service) moderatorAction(ctx context.Context, roomID, viewerHash string, action func(*domain.Room)) error {
	rs := s.getRoom(roomID)
	if rs == nil {
		return notFound("room not found")
	}

	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return notFound("room not found")
	}
	if !rs.room.IsModerator(viewerHash) {
		return forbidden("only the facilitator can do that")
	}
	action(rs.room)
	rs.room.Touch(s.clock.Now())
	if err := s.repo.Save(ctx, rs.room); err != nil {
		log.Printf("saving room %s after moderator action: %v", rs.room.ID, err)
		return internalErr("could not save the room state", err)
	}
	rs.broadcast()
	return nil
}

// State returns the projection of a room for the given viewer.
func (s *Service) State(_ context.Context, roomID, viewerHash string) (domain.RoomView, error) {
	rs := s.getRoom(roomID)
	if rs == nil {
		return domain.RoomView{}, notFound("room not found")
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return domain.RoomView{}, notFound("room not found")
	}
	return domain.BuildView(rs.room, viewerHash), nil
}

// Subscription is a live stream of room views for a single viewer.
type Subscription struct {
	Initial []byte
	Events  <-chan []byte

	rs *roomState
	ch chan []byte
}

// Close unregisters the subscription.
func (sub *Subscription) Close() {
	sub.rs.mu.Lock()
	delete(sub.rs.subs, sub.ch)
	sub.rs.mu.Unlock()
}

// Subscribe registers a live viewer and returns the initial snapshot plus a
// channel that receives subsequent views.
func (s *Service) Subscribe(roomID, viewerHash string) (*Subscription, error) {
	rs := s.getRoom(roomID)
	if rs == nil {
		return nil, notFound("room not found")
	}
	ch := make(chan []byte, 32)

	rs.mu.Lock()
	if rs.closed {
		rs.mu.Unlock()
		return nil, notFound("room not found")
	}
	if len(rs.subs) >= maxSubscribers {
		rs.mu.Unlock()
		return nil, tooMany("this room has too many open connections")
	}
	rs.subs[ch] = viewerHash
	initial, err := json.Marshal(domain.BuildView(rs.room, viewerHash))
	rs.mu.Unlock()
	if err != nil {
		return nil, internalErr("could not encode room state", err)
	}
	return &Subscription{Initial: initial, Events: ch, rs: rs, ch: ch}, nil
}

func (s *Service) getRoom(id string) *roomState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.rooms[id]
}

func (rs *roomState) broadcast() {
	for ch, viewer := range rs.subs {
		data, err := json.Marshal(domain.BuildView(rs.room, viewer))
		if err != nil {
			continue
		}
		select {
		case ch <- data:
		default:
		}
	}
}

// RunGC periodically evicts idle rooms until ctx is cancelled.
func (s *Service) RunGC(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.collect(ctx)
		}
	}
}

func (s *Service) collect(ctx context.Context) {
	cutoff := s.clock.Now().Add(-domain.RoomExpiry)
	var stale []string

	s.mu.Lock()
	for id, rs := range s.rooms {
		rs.mu.Lock()
		idle := !rs.closed && rs.room.LastActivity.Before(cutoff) && len(rs.subs) == 0
		if idle {
			rs.closed = true
		}
		rs.mu.Unlock()
		if idle {
			delete(s.rooms, id)
			stale = append(stale, id)
		}
	}
	s.mu.Unlock()

	if len(stale) > 0 {
		if err := s.repo.Delete(ctx, stale); err != nil {
			log.Printf("removing %d expired room(s) from database: %v", len(stale), err)
		}
	}
}

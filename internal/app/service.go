// Package app implements the application use cases. It depends only on the
// domain model and on the outbound ports, never on a concrete transport or
// storage technology.
package app

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"planningpoker/internal/domain"
	"planningpoker/internal/ports"
)

const (
	defaultMaxRooms       = 10000
	defaultMaxSubscribers = 64
	defaultRoomTTL        = domain.RoomExpiry
)

// Service coordinates room use cases over an in-memory registry, persisting
// aggregates through the repository port.
type Service struct {
	clock ports.Clock
	ids   ports.IDGenerator
	repo  ports.RoomRepository

	maxRooms       int
	maxSubscribers int
	roomTTL        time.Duration

	votes       atomic.Uint64
	reveals     atomic.Uint64
	gcRuns      atomic.Uint64
	gcEvictions atomic.Uint64

	mu    sync.RWMutex
	rooms map[string]*roomState
}

// Option customizes the service at construction time.
type Option func(*Service)

// WithLimits overrides the default capacity and expiry limits. Non-positive
// values keep the corresponding default.
func WithLimits(maxRooms, maxSubscribers int, roomTTL time.Duration) Option {
	return func(s *Service) {
		if maxRooms > 0 {
			s.maxRooms = maxRooms
		}
		if maxSubscribers > 0 {
			s.maxSubscribers = maxSubscribers
		}
		if roomTTL > 0 {
			s.roomTTL = roomTTL
		}
	}
}

// Metrics is a point-in-time snapshot of service counters.
type Metrics struct {
	Rooms       int
	Subscribers int
	Votes       uint64
	Reveals     uint64
	GCRuns      uint64
	GCEvictions uint64
}

// roomState couples a domain room with the process-local concerns (mutex,
// live subscribers, lifecycle flag) that the pure domain must not know about.
type roomState struct {
	room   *domain.Room
	mu     sync.Mutex
	subs   map[*subscriber]struct{}
	seq    uint64
	closed bool
}

// subscriber is a live viewer attached to a room. Each subscriber keeps the
// latest projection and a sequence number; broadcasts replace the pending
// payload instead of queueing, so a slow client never loses the final state.
type subscriber struct {
	viewerHash string
	seq        uint64
	data       []byte
	notify     chan struct{}
	done       chan struct{}
}

func newRoomState(room *domain.Room) *roomState {
	return &roomState{room: room, subs: map[*subscriber]struct{}{}}
}

// NewService wires the application core to its outbound ports.
func NewService(clock ports.Clock, ids ports.IDGenerator, repo ports.RoomRepository, opts ...Option) *Service {
	s := &Service{
		clock:          clock,
		ids:            ids,
		repo:           repo,
		maxRooms:       defaultMaxRooms,
		maxSubscribers: defaultMaxSubscribers,
		roomTTL:        defaultRoomTTL,
		rooms:          map[string]*roomState{},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// Metrics returns a snapshot of service counters and gauges.
func (s *Service) Metrics() Metrics {
	s.mu.RLock()
	states := make([]*roomState, 0, len(s.rooms))
	for _, rs := range s.rooms {
		states = append(states, rs)
	}
	s.mu.RUnlock()

	subscribers := 0
	for _, rs := range states {
		rs.mu.Lock()
		subscribers += len(rs.subs)
		rs.mu.Unlock()
	}
	return Metrics{
		Rooms:       len(states),
		Subscribers: subscribers,
		Votes:       s.votes.Load(),
		Reveals:     s.reveals.Load(),
		GCRuns:      s.gcRuns.Load(),
		GCEvictions: s.gcEvictions.Load(),
	}
}

// Load hydrates the in-memory registry from the repository.
func (s *Service) Load(ctx context.Context) (int, error) {
	rooms, err := s.repo.Load(ctx, s.clock.Now())
	if err != nil {
		return 0, err
	}
	sort.Slice(rooms, func(i, j int) bool {
		return rooms[i].LastActivity.After(rooms[j].LastActivity)
	})
	if len(rooms) > s.maxRooms {
		excess := rooms[s.maxRooms:]
		ids := make([]string, 0, len(excess))
		for _, room := range excess {
			ids = append(ids, room.ID)
		}
		slog.Info("trimming excess rooms", "stored", len(rooms), "kept", s.maxRooms, "removed", len(ids))
		if err := s.repo.Delete(ctx, ids); err != nil {
			slog.Warn("removing excess rooms from database", "error", err)
		}
		rooms = rooms[:s.maxRooms]
	}
	s.mu.Lock()
	for _, room := range rooms {
		s.rooms[room.ID] = newRoomState(room)
	}
	n := len(s.rooms)
	s.mu.Unlock()
	return n, nil
}

// Exists reports whether a live room is registered under roomID.
func (s *Service) Exists(roomID string) bool {
	rs := s.getRoom(roomID)
	if rs == nil {
		return false
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return !rs.closed
}

// Ready reports whether the backing store is reachable.
func (s *Service) Ready(ctx context.Context) error {
	return s.repo.Ping(ctx)
}

// CreateRoomInput carries the parameters for a new room.
type CreateRoomInput struct {
	Name       string
	RoomName   string
	Topic      string
	Deck       string
	Passcode   string
	ViewerHash string
}

// CreateRoomResult is returned once when a room is created. RecoveryCode is
// shown only to the creator and can be used to reclaim facilitator access.
type CreateRoomResult struct {
	ID           string
	RecoveryCode string
}

func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte("pp-secret:" + secret))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func secureEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func validatePasscode(passcode string) error {
	n := utf8.RuneCountInString(passcode)
	if n < 4 || n > 32 {
		return invalid("passcode must be 4 to 32 characters")
	}
	for _, r := range passcode {
		if unicode.IsControl(r) {
			return invalid("passcode contains invalid characters")
		}
	}
	return nil
}

// CreateRoom starts a session and seats the creator as facilitator.
func (s *Service) CreateRoom(ctx context.Context, in CreateRoomInput) (string, error) {
	res, err := s.CreateRoomWithRecovery(ctx, in)
	return res.ID, err
}

// CreateRoomWithRecovery starts a session and returns the one-time recovery
// code that can restore facilitator access if the host loses their session.
func (s *Service) CreateRoomWithRecovery(ctx context.Context, in CreateRoomInput) (CreateRoomResult, error) {
	deckID := domain.NormalizeDeckID(in.Deck)
	roomName := domain.SanitizeText(in.RoomName, 60)
	if roomName == "" {
		roomName = "My team"
	}
	topic := domain.SanitizeText(in.Topic, 120)
	if topic == "" {
		topic = "First topic"
	}
	passcode := strings.TrimSpace(in.Passcode)
	if passcode != "" {
		if err := validatePasscode(passcode); err != nil {
			return CreateRoomResult{}, err
		}
	}

	room := domain.NewRoom(roomName, topic, deckID)
	if passcode != "" {
		room.PasscodeHash = hashSecret(passcode)
	}
	recovery := s.ids.NewParticipantID()
	room.RecoveryHash = hashSecret(recovery)
	moderator := &domain.Participant{
		ID:        s.ids.NewParticipantID(),
		Name:      domain.CleanName(in.Name),
		TokenHash: in.ViewerHash,
	}
	room.ModeratorID = moderator.ID
	room.AddParticipant(moderator)
	room.Touch(s.clock.Now())

	s.mu.Lock()
	if len(s.rooms) >= s.maxRooms {
		s.mu.Unlock()
		return CreateRoomResult{}, capacity("server is at capacity, try again later")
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
		slog.Warn("saving new room", "room", room.ID, "error", err)
		return CreateRoomResult{}, internalErr("could not save the room", err)
	}
	return CreateRoomResult{ID: room.ID, RecoveryCode: recovery}, nil
}

// Join seats the viewer as a voter, creating or renaming their record.
func (s *Service) Join(ctx context.Context, roomID, viewerHash, name string) error {
	return s.JoinWithRole(ctx, roomID, viewerHash, name, string(domain.RoleVoter))
}

// JoinWithRole seats the viewer as a voter or watcher, creating or updating
// their participant record. Joining as a watcher clears any existing vote.
func (s *Service) JoinWithRole(ctx context.Context, roomID, viewerHash, name, roleValue string) error {
	return s.JoinWithPasscode(ctx, roomID, viewerHash, name, roleValue, "")
}

// JoinWithPasscode is JoinWithRole with room passcode support. Existing
// participants may rejoin a locked room; new participants need the passcode
// when one is configured.
func (s *Service) JoinWithPasscode(ctx context.Context, roomID, viewerHash, name, roleValue, passcode string) error {
	rs := s.getRoom(roomID)
	if rs == nil {
		return notFound("room not found")
	}
	rawName := strings.TrimSpace(name)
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
		if rawName != "" {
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
		if rs.room.Locked {
			return conflict("this room is locked")
		}
		if rs.room.PasscodeHash != "" {
			passcode = strings.TrimSpace(passcode)
			if passcode == "" {
				return forbidden("this room requires a passcode")
			}
			if !secureEqual(hashSecret(passcode), rs.room.PasscodeHash) {
				return forbidden("incorrect room passcode")
			}
		}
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
		slog.Warn("saving room after join", "room", rs.room.ID, "error", err)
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
		slog.Warn("saving room after vote", "room", rs.room.ID, "error", err)
		return internalErr("could not save the room state", err)
	}
	s.votes.Add(1)
	rs.broadcast()
	return nil
}

// Reveal exposes all votes.
func (s *Service) Reveal(ctx context.Context, roomID, viewerHash string) error {
	err := s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) error {
		if room.VotedCount() == 0 {
			return invalid("there are no votes to reveal")
		}
		room.Revealed = true
		room.TimerEndsAt = time.Time{}
		return nil
	})
	if err == nil {
		s.reveals.Add(1)
	}
	return err
}

// Reset clears all votes and hides the results.
func (s *Service) Reset(ctx context.Context, roomID, viewerHash string) error {
	return s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) error {
		room.ClearVotes()
		room.Revealed = false
		room.TimerEndsAt = time.Time{}
		return nil
	})
}

// SetTopic updates the topic and voting scale, clearing votes. Any votes in
// the current round are archived to the history first.
func (s *Service) SetTopic(ctx context.Context, roomID, viewerHash, topic, deckID string) error {
	topic = domain.SanitizeText(topic, 120)
	if topic == "" {
		return invalid("topic is required")
	}
	if _, ok := domain.LookupDeck(deckID); !ok {
		return invalid("unknown voting scale")
	}
	return s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) error {
		if room.HasVotes() && room.Revealed {
			room.AppendHistory(room.SnapshotRound(s.clock.Now()))
		}
		room.Topic = topic
		room.Deck = deckID
		room.ClearVotes()
		room.ResetWeights()
		room.Revealed = false
		room.TimerEndsAt = time.Time{}
		return nil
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
		slog.Warn("saving room after participant update", "room", rs.room.ID, "error", err)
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
	return s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) error {
		room.Name = name
		return nil
	})
}

// Leave removes the viewer from the room. If the facilitator leaves, the
// earliest seated voter takes over (or the next participant is promoted). The
// room is deleted when the last participant leaves.
func (s *Service) Leave(ctx context.Context, roomID, viewerHash string) error {
	rs := s.getRoom(roomID)
	if rs == nil {
		return notFound("room not found")
	}

	rs.mu.Lock()
	if rs.closed {
		rs.mu.Unlock()
		return notFound("room not found")
	}
	p := rs.room.ParticipantByToken(viewerHash)
	if p == nil {
		rs.mu.Unlock()
		return forbidden("you are not in this room")
	}
	leavingID := p.ID
	wasModerator := leavingID == rs.room.ModeratorID
	rs.room.RemoveParticipant(leavingID)
	rs.closeSubscribersLocked(viewerHash)
	if len(rs.room.Order) == 0 {
		rs.closed = true
		rs.closeSubscribersLocked("")
		rs.mu.Unlock()
		s.mu.Lock()
		if s.rooms[roomID] == rs {
			delete(s.rooms, roomID)
		}
		s.mu.Unlock()
		if err := s.repo.Delete(ctx, []string{roomID}); err != nil {
			slog.Warn("deleting empty room", "room", roomID, "error", err)
			return internalErr("could not delete the room", err)
		}
		return nil
	}
	if wasModerator {
		next := rs.room.NextModeratorID(leavingID)
		if next != "" {
			rs.room.SetModerator(next)
		}
	}
	rs.room.Touch(s.clock.Now())
	if err := s.repo.Save(ctx, rs.room); err != nil {
		rs.mu.Unlock()
		slog.Warn("saving room after leave", "room", rs.room.ID, "error", err)
		return internalErr("could not save the room state", err)
	}
	rs.broadcast()
	rs.mu.Unlock()
	return nil
}

// Kick removes a participant. Only the facilitator may kick, and the
// facilitator cannot kick themselves (use Transfer or Leave instead).
func (s *Service) Kick(ctx context.Context, roomID, viewerHash, participantID string) error {
	if !domain.ValidParticipantID(participantID) {
		return invalid("unknown participant")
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
	if participantID == rs.room.ModeratorID {
		return invalid("the facilitator cannot kick themselves")
	}
	target := rs.room.Participants[participantID]
	if target == nil {
		return notFound("participant not found")
	}
	rs.room.RemoveParticipant(participantID)
	rs.closeSubscribersLocked(target.TokenHash)
	rs.room.Touch(s.clock.Now())
	if err := s.repo.Save(ctx, rs.room); err != nil {
		slog.Warn("saving room after kick", "room", rs.room.ID, "error", err)
		return internalErr("could not save the room state", err)
	}
	rs.broadcast()
	return nil
}

// Transfer makes another voter the facilitator.
func (s *Service) Transfer(ctx context.Context, roomID, viewerHash, participantID string) error {
	if !domain.ValidParticipantID(participantID) {
		return invalid("unknown participant")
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
	target := rs.room.Participants[participantID]
	if target == nil {
		return notFound("participant not found")
	}
	if target.ID == rs.room.ModeratorID {
		return invalid("that participant is already the facilitator")
	}
	if target.IsWatcher() {
		return invalid("the facilitator must be a voter")
	}
	rs.room.ModeratorID = target.ID
	rs.room.Touch(s.clock.Now())
	if err := s.repo.Save(ctx, rs.room); err != nil {
		slog.Warn("saving room after transfer", "room", rs.room.ID, "error", err)
		return internalErr("could not save the room state", err)
	}
	rs.broadcast()
	return nil
}

// Reclaim restores facilitator access using the room recovery code. The
// caller must already be a voter in the room.
func (s *Service) Reclaim(ctx context.Context, roomID, viewerHash, code string) error {
	code = strings.TrimSpace(code)
	if code == "" {
		return invalid("recovery code is required")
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
	self := rs.room.ParticipantByToken(viewerHash)
	if self == nil {
		return forbidden("join the room before reclaiming facilitator")
	}
	if self.IsWatcher() {
		return invalid("join as a voter to reclaim facilitator")
	}
	if rs.room.RecoveryHash == "" || !secureEqual(hashSecret(code), rs.room.RecoveryHash) {
		return forbidden("invalid recovery code")
	}
	rs.room.SetModerator(self.ID)
	rs.room.Touch(s.clock.Now())
	if err := s.repo.Save(ctx, rs.room); err != nil {
		slog.Warn("saving room after reclaim", "room", rs.room.ID, "error", err)
		return internalErr("could not save the room state", err)
	}
	rs.broadcast()
	return nil
}

// SetLocked locks or unlocks new joins.
func (s *Service) SetLocked(ctx context.Context, roomID, viewerHash string, locked bool) error {
	return s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) error {
		room.Locked = locked
		return nil
	})
}

// SetPasscode sets, changes, or clears the room passcode. An empty passcode
// removes the requirement.
func (s *Service) SetPasscode(ctx context.Context, roomID, viewerHash, passcode string) error {
	passcode = strings.TrimSpace(passcode)
	hash := ""
	if passcode != "" {
		if err := validatePasscode(passcode); err != nil {
			return err
		}
		hash = hashSecret(passcode)
	}
	return s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) error {
		room.PasscodeHash = hash
		return nil
	})
}

// DeleteRoom removes the room and disconnects all viewers.
func (s *Service) DeleteRoom(ctx context.Context, roomID, viewerHash string) error {
	s.mu.Lock()
	rs := s.rooms[roomID]
	if rs == nil {
		s.mu.Unlock()
		return notFound("room not found")
	}
	rs.mu.Lock()
	if rs.closed {
		rs.mu.Unlock()
		s.mu.Unlock()
		return notFound("room not found")
	}
	if !rs.room.IsModerator(viewerHash) {
		rs.mu.Unlock()
		s.mu.Unlock()
		return forbidden("only the facilitator can do that")
	}
	rs.closed = true
	rs.closeSubscribersLocked("")
	delete(s.rooms, roomID)
	rs.mu.Unlock()
	s.mu.Unlock()
	if err := s.repo.Delete(ctx, []string{roomID}); err != nil {
		slog.Warn("deleting room", "room", roomID, "error", err)
		return internalErr("could not delete the room", err)
	}
	return nil
}

// Extend refreshes the room's idle timer so it is kept longer.
func (s *Service) Extend(ctx context.Context, roomID, viewerHash string) error {
	return s.moderatorAction(ctx, roomID, viewerHash, func(*domain.Room) error { return nil })
}

// SetQueue replaces the facilitator's topic backlog.
func (s *Service) SetQueue(ctx context.Context, roomID, viewerHash string, topics []string) error {
	if len(topics) > domain.MaxQueue {
		return invalid(fmt.Sprintf("the queue is limited to %d topics", domain.MaxQueue))
	}
	clean := make([]string, 0, len(topics))
	for _, t := range topics {
		t = domain.SanitizeText(t, 120)
		if t != "" {
			clean = append(clean, t)
		}
	}
	return s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) error {
		room.Queue = clean
		return nil
	})
}

// NextTopic archives the current round and starts the first queued topic.
func (s *Service) NextTopic(ctx context.Context, roomID, viewerHash string) error {
	return s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) error {
		if len(room.Queue) == 0 {
			return invalid("add a topic to the queue first")
		}
		if room.HasVotes() && room.Revealed {
			room.AppendHistory(room.SnapshotRound(s.clock.Now()))
		}
		room.Topic = room.Queue[0]
		room.Queue = append([]string(nil), room.Queue[1:]...)
		room.ClearVotes()
		room.ResetWeights()
		room.Revealed = false
		room.TimerEndsAt = time.Time{}
		return nil
	})
}

// SetTimer starts a countdown timer for seconds, or clears it when seconds is
// zero. Only the facilitator may control the timer.
func (s *Service) SetTimer(ctx context.Context, roomID, viewerHash string, seconds int) error {
	if seconds != 0 && (seconds < domain.MinTimerSeconds || seconds > domain.MaxTimerSeconds) {
		return invalid(fmt.Sprintf("timer must be between %d and %d seconds", domain.MinTimerSeconds, domain.MaxTimerSeconds))
	}
	return s.moderatorAction(ctx, roomID, viewerHash, func(room *domain.Room) error {
		if seconds == 0 {
			room.TimerEndsAt = time.Time{}
		} else {
			room.TimerEndsAt = s.clock.Now().Add(time.Duration(seconds) * time.Second)
		}
		return nil
	})
}

func (s *Service) moderatorAction(ctx context.Context, roomID, viewerHash string, action func(*domain.Room) error) error {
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
	if err := action(rs.room); err != nil {
		return err
	}
	rs.room.Touch(s.clock.Now())
	if err := s.repo.Save(ctx, rs.room); err != nil {
		slog.Warn("saving room after moderator action", "room", rs.room.ID, "error", err)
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
	Initial    []byte
	InitialSeq uint64

	rs  *roomState
	sub *subscriber
}

// Notify signals that a newer snapshot is available.
func (sub *Subscription) Notify() <-chan struct{} { return sub.sub.notify }

// Done is closed when the subscription is closed or the room is evicted.
func (sub *Subscription) Done() <-chan struct{} { return sub.sub.done }

// Snapshot returns the latest projection and its sequence number. The boolean
// is false once the subscription is no longer registered.
func (sub *Subscription) Snapshot() ([]byte, uint64, bool) {
	sub.rs.mu.Lock()
	defer sub.rs.mu.Unlock()
	if _, ok := sub.rs.subs[sub.sub]; !ok {
		return nil, 0, false
	}
	return sub.sub.data, sub.sub.seq, true
}

// Close unregisters the subscription. It is safe to call more than once.
func (sub *Subscription) Close() {
	sub.rs.mu.Lock()
	defer sub.rs.mu.Unlock()
	if _, ok := sub.rs.subs[sub.sub]; ok {
		delete(sub.rs.subs, sub.sub)
		close(sub.sub.done)
	}
}

// Subscribe registers a live viewer and returns the initial snapshot plus a
// subscription that receives subsequent views.
func (s *Service) Subscribe(roomID, viewerHash string) (*Subscription, error) {
	rs := s.getRoom(roomID)
	if rs == nil {
		return nil, notFound("room not found")
	}

	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.closed {
		return nil, notFound("room not found")
	}
	if len(rs.subs) >= s.maxSubscribers {
		return nil, tooMany("this room has too many open connections")
	}
	initial, err := json.Marshal(domain.BuildView(rs.room, viewerHash))
	if err != nil {
		return nil, internalErr("could not encode room state", err)
	}
	rs.room.Touch(s.clock.Now())
	sub := &subscriber{
		viewerHash: viewerHash,
		seq:        rs.seq,
		data:       initial,
		notify:     make(chan struct{}, 1),
		done:       make(chan struct{}),
	}
	rs.subs[sub] = struct{}{}
	return &Subscription{Initial: initial, InitialSeq: rs.seq, rs: rs, sub: sub}, nil
}

func (rs *roomState) closeSubscribersLocked(viewerHash string) {
	for sub := range rs.subs {
		if viewerHash == "" || sub.viewerHash == viewerHash {
			delete(rs.subs, sub)
			close(sub.done)
		}
	}
}

func (s *Service) getRoom(id string) *roomState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.rooms[id]
}

// broadcast publishes the latest projection to every subscriber. It coalesces
// updates: each subscriber keeps only the newest payload and is signalled once.
func (rs *roomState) broadcast() {
	rs.seq++
	for sub := range rs.subs {
		data, err := json.Marshal(domain.BuildView(rs.room, sub.viewerHash))
		if err != nil {
			continue
		}
		sub.seq = rs.seq
		sub.data = data
		select {
		case sub.notify <- struct{}{}:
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
	s.gcRuns.Add(1)
	cutoff := s.clock.Now().Add(-s.roomTTL)
	var stale []string

	s.mu.Lock()
	for id, rs := range s.rooms {
		rs.mu.Lock()
		idle := !rs.closed && rs.room.LastActivity.Before(cutoff)
		if idle {
			rs.closed = true
			rs.closeSubscribersLocked("")
		}
		rs.mu.Unlock()
		if idle {
			delete(s.rooms, id)
			stale = append(stale, id)
		}
	}
	s.mu.Unlock()

	if len(stale) > 0 {
		s.gcEvictions.Add(uint64(len(stale)))
		if err := s.repo.Delete(ctx, stale); err != nil {
			slog.Warn("removing expired rooms from database", "count", len(stale), "error", err)
		}
	}
}

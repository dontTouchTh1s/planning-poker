package domain

import "time"

// MaxParticipants caps the number of players in a single room.
const MaxParticipants = 12

// RoomExpiry is how long an idle room is kept around.
const RoomExpiry = 12 * time.Hour

// Backlog and history limits.
const (
	MaxQueue   = 50
	MaxHistory = 100
)

// Voting timer bounds (seconds).
const (
	MinTimerSeconds = 10
	MaxTimerSeconds = 3600
)

// Room is the aggregate root for a planning session.
//
// The type is intentionally free of locks and I/O; concurrency and persistence
// are concerns of the application and adapter layers.
type Room struct {
	ID           string
	Name         string
	Topic        string
	Deck         string
	Revealed     bool
	ModeratorID  string
	Order        []string
	Participants map[string]*Participant
	ByToken      map[string]*Participant
	LastActivity time.Time
	Locked       bool
	PasscodeHash string
	RecoveryHash string
	Queue        []string
	History      []RoundResult
	TimerEndsAt  time.Time
}

// NewRoom creates an empty room with the supplied metadata.
func NewRoom(name, topic, deckID string) *Room {
	return &Room{
		Name:         name,
		Topic:        topic,
		Deck:         deckID,
		Participants: map[string]*Participant{},
		ByToken:      map[string]*Participant{},
	}
}

// AddParticipant seats p, keeping both the id and token indexes in sync.
func (r *Room) AddParticipant(p *Participant) {
	p.Role = NormalizeRole(string(p.Role))
	p.Weight = NormalizeWeight(p.Weight)
	if p.IsWatcher() {
		p.Vote = ""
	}
	r.Participants[p.ID] = p
	r.ByToken[p.TokenHash] = p
	r.Order = append(r.Order, p.ID)
}

// ParticipantByToken returns the participant owning tokenHash, if any.
func (r *Room) ParticipantByToken(tokenHash string) *Participant {
	if tokenHash == "" {
		return nil
	}
	return r.ByToken[tokenHash]
}

// IsModerator reports whether tokenHash belongs to the facilitator.
func (r *Room) IsModerator(tokenHash string) bool {
	p := r.ParticipantByToken(tokenHash)
	return p != nil && p.ID == r.ModeratorID
}

// ClearVotes removes every vote from the room.
func (r *Room) ClearVotes() {
	for _, p := range r.Participants {
		p.Vote = ""
	}
}

// ResetWeights restores the default vote weight for every participant. Weights
// are scoped to a voting topic, so a new topic starts from equal footing.
func (r *Room) ResetWeights() {
	for _, p := range r.Participants {
		p.Weight = DefaultWeight
	}
}

// Touch records activity at the given instant.
func (r *Room) Touch(now time.Time) {
	r.LastActivity = now
}

// VotedCount returns the number of participants who have cast a vote.
func (r *Room) VotedCount() int {
	n := 0
	for _, p := range r.Participants {
		if p.Vote != "" {
			n++
		}
	}
	return n
}

// RemoveParticipant deletes the participant from every index.
func (r *Room) RemoveParticipant(id string) *Participant {
	p := r.Participants[id]
	if p == nil {
		return nil
	}
	delete(r.Participants, id)
	if p.TokenHash != "" && r.ByToken[p.TokenHash] == p {
		delete(r.ByToken, p.TokenHash)
	}
	for i, oid := range r.Order {
		if oid == id {
			r.Order = append(r.Order[:i], r.Order[i+1:]...)
			break
		}
	}
	return p
}

// NextModeratorID returns the participant who should take over when the
// current facilitator leaves. Voters are preferred; the earliest seated
// participant is the fallback.
func (r *Room) NextModeratorID(exclude string) string {
	fallback := ""
	for _, id := range r.Order {
		if id == exclude {
			continue
		}
		p := r.Participants[id]
		if p == nil {
			continue
		}
		if fallback == "" {
			fallback = p.ID
		}
		if !p.IsWatcher() {
			return p.ID
		}
	}
	return fallback
}

// SetModerator makes participant id the facilitator. The facilitator must be
// able to vote, so a watcher is promoted to voter.
func (r *Room) SetModerator(id string) bool {
	p := r.Participants[id]
	if p == nil {
		return false
	}
	p.Role = RoleVoter
	r.ModeratorID = id
	return true
}

// HasVotes reports whether at least one participant has cast a vote.
func (r *Room) HasVotes() bool { return r.VotedCount() > 0 }

// SnapshotRound captures the current round for the history backlog.
func (r *Room) SnapshotRound(at time.Time) RoundResult {
	deck := Decks[r.Deck]
	res := RoundResult{
		Topic:    r.Topic,
		Deck:     r.Deck,
		DeckName: deck.Name,
		Revealed: r.Revealed,
		At:       at,
	}
	for _, id := range r.Order {
		p := r.Participants[id]
		if p == nil || p.IsWatcher() || p.Vote == "" {
			continue
		}
		res.Votes = append(res.Votes, RoundVote{
			ParticipantID: p.ID,
			Name:          p.Name,
			Vote:          p.Vote,
			Weight:        NormalizeWeight(p.Weight),
		})
	}
	if len(res.Votes) > 0 {
		res.Stats = computeStats(r)
	}
	return res
}

// AppendHistory appends a round snapshot, keeping the most recent entries.
func (r *Room) AppendHistory(round RoundResult) {
	r.History = append(r.History, round)
	if len(r.History) > MaxHistory {
		r.History = append([]RoundResult(nil), r.History[len(r.History)-MaxHistory:]...)
	}
}

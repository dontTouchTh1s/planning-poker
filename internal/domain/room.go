package domain

import "time"

// MaxParticipants caps the number of players in a single room.
const MaxParticipants = 12

// RoomExpiry is how long an idle room is kept around.
const RoomExpiry = 12 * time.Hour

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

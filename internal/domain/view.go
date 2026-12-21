package domain

import "time"

type ParticipantView struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Vote        string  `json:"vote"`
	Weight      float64 `json:"weight"`
	Role        string  `json:"role"`
	HasVoted    bool    `json:"hasVoted"`
	IsSelf      bool    `json:"isSelf"`
	IsModerator bool    `json:"isModerator"`
	IsWatcher   bool    `json:"isWatcher"`
}

type RoomView struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Topic            string            `json:"topic"`
	Deck             string            `json:"deck"`
	DeckName         string            `json:"deckName"`
	Cards            []string          `json:"cards"`
	Numeric          bool              `json:"numeric"`
	Revealed         bool              `json:"revealed"`
	IsModerator      bool              `json:"isModerator"`
	IsWatcher        bool              `json:"isWatcher"`
	VotedCount       int               `json:"votedCount"`
	VoterCount       int               `json:"voterCount"`
	WatcherCount     int               `json:"watcherCount"`
	Locked           bool              `json:"locked"`
	PasscodeRequired bool              `json:"passcodeRequired"`
	Queue            []string          `json:"queue"`
	History          []RoundResult     `json:"history"`
	TimerEndsAt      *time.Time        `json:"timerEndsAt,omitempty"`
	Participants     []ParticipantView `json:"participants"`
	Stats            *Stats            `json:"stats,omitempty"`
}

// BuildView projects a room for a viewer identified by their token hash.
// Votes stay hidden until the room is revealed, except for the viewer's own.
func BuildView(room *Room, viewerTokenHash string) RoomView {
	deck := Decks[room.Deck]
	cards := deck.Cards
	if cards == nil {
		cards = []string{}
	}
	self := room.ParticipantByToken(viewerTokenHash)
	view := RoomView{
		ID:               room.ID,
		Name:             room.Name,
		Topic:            room.Topic,
		Deck:             room.Deck,
		DeckName:         deck.Name,
		Cards:            cards,
		Numeric:          deck.Numeric,
		Revealed:         room.Revealed,
		IsModerator:      self != nil && self.ID == room.ModeratorID,
		IsWatcher:        self != nil && self.IsWatcher(),
		Locked:           room.Locked,
		PasscodeRequired: room.PasscodeHash != "",
		Queue:            append([]string{}, room.Queue...),
		History:          append([]RoundResult{}, room.History...),
		Participants:     make([]ParticipantView, 0, len(room.Order)),
	}
	if !room.TimerEndsAt.IsZero() {
		t := room.TimerEndsAt
		view.TimerEndsAt = &t
	}
	for _, pid := range room.Order {
		p := room.Participants[pid]
		if p == nil {
			continue
		}
		role := p.Role
		if role == "" {
			role = RoleVoter
		}
		pv := ParticipantView{
			ID:          p.ID,
			Name:        p.Name,
			Weight:      NormalizeWeight(p.Weight),
			Role:        string(role),
			HasVoted:    p.Vote != "",
			IsSelf:      self != nil && p.ID == self.ID,
			IsModerator: p.ID == room.ModeratorID,
			IsWatcher:   p.IsWatcher(),
		}
		if room.Revealed || (self != nil && p.ID == self.ID) {
			pv.Vote = p.Vote
		}
		if pv.HasVoted {
			view.VotedCount++
		}
		if p.IsWatcher() {
			view.WatcherCount++
		} else {
			view.VoterCount++
		}
		view.Participants = append(view.Participants, pv)
	}
	if room.Revealed {
		view.Stats = computeStats(room)
	}
	return view
}

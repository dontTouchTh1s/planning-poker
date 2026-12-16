package domain

type ParticipantView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Vote        string `json:"vote"`
	HasVoted    bool   `json:"hasVoted"`
	IsSelf      bool   `json:"isSelf"`
	IsModerator bool   `json:"isModerator"`
}

type RoomView struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Topic        string            `json:"topic"`
	Deck         string            `json:"deck"`
	DeckName     string            `json:"deckName"`
	Cards        []string          `json:"cards"`
	Numeric      bool              `json:"numeric"`
	Revealed     bool              `json:"revealed"`
	IsModerator  bool              `json:"isModerator"`
	VotedCount   int               `json:"votedCount"`
	Participants []ParticipantView `json:"participants"`
	Stats        *Stats            `json:"stats,omitempty"`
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
		ID:           room.ID,
		Name:         room.Name,
		Topic:        room.Topic,
		Deck:         room.Deck,
		DeckName:     deck.Name,
		Cards:        cards,
		Numeric:      deck.Numeric,
		Revealed:     room.Revealed,
		IsModerator:  self != nil && self.ID == room.ModeratorID,
		Participants: make([]ParticipantView, 0, len(room.Order)),
	}
	for _, pid := range room.Order {
		p := room.Participants[pid]
		if p == nil {
			continue
		}
		pv := ParticipantView{
			ID:          p.ID,
			Name:        p.Name,
			HasVoted:    p.Vote != "",
			IsSelf:      self != nil && p.ID == self.ID,
			IsModerator: p.ID == room.ModeratorID,
		}
		if room.Revealed || (self != nil && p.ID == self.ID) {
			pv.Vote = p.Vote
		}
		if pv.HasVoted {
			view.VotedCount++
		}
		view.Participants = append(view.Participants, pv)
	}
	if room.Revealed {
		view.Stats = computeStats(room)
	}
	return view
}

package domain

import "time"

// RoundVote is a single cast vote captured in a completed round.
type RoundVote struct {
	ParticipantID string  `json:"participantId"`
	Name          string  `json:"name"`
	Vote          string  `json:"vote"`
	Weight        float64 `json:"weight"`
}

// RoundResult is a completed or archived voting round.
type RoundResult struct {
	Topic    string      `json:"topic"`
	Deck     string      `json:"deck"`
	DeckName string      `json:"deckName"`
	Revealed bool        `json:"revealed"`
	Votes    []RoundVote `json:"votes"`
	Stats    *Stats      `json:"stats,omitempty"`
	At       time.Time   `json:"at"`
}

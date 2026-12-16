package domain

import (
	"errors"
	"math"
	"strconv"
)

// Deck describes a voting scale.
type Deck struct {
	Name    string
	Cards   []string
	Numeric bool
}

// Decks is the catalogue of supported voting scales.
var Decks = map[string]Deck{
	"fibonacci": {
		Name:  "Fibonacci",
		Cards: []string{"0", "1", "2", "3", "5", "8", "13", "21", "34", "55", "89", "?"},
	},
	"modified": {
		Name:  "Modified Fibonacci",
		Cards: []string{"0", "½", "1", "2", "3", "5", "8", "13", "20", "40", "100", "?"},
	},
	"powers": {
		Name:  "Powers of two",
		Cards: []string{"0", "1", "2", "4", "8", "16", "32", "64", "?"},
	},
	"tshirt": {
		Name:  "T-shirt sizes",
		Cards: []string{"XS", "S", "M", "L", "XL", "XXL", "?"},
	},
	"hours": {
		Name:    "Hours",
		Numeric: true,
	},
}

// DefaultDeck is the voting scale used when an unknown deck is requested.
const DefaultDeck = "fibonacci"

// LookupDeck returns the deck registered under id.
func LookupDeck(id string) (Deck, bool) {
	deck, ok := Decks[id]
	return deck, ok
}

// NormalizeDeckID falls back to the default deck when id is unknown.
func NormalizeDeckID(id string) string {
	if _, ok := Decks[id]; ok {
		return id
	}
	return DefaultDeck
}

// ValidateVote reports whether val is an acceptable card for deckID.
func ValidateVote(deckID, val string) error {
	deck, ok := Decks[deckID]
	if !ok {
		return errors.New("unknown voting scale")
	}
	if deck.Numeric {
		if len(val) > 24 {
			return errors.New("number is too long")
		}
		f, err := strconv.ParseFloat(val, 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return errors.New("enter a valid number")
		}
		if f < 0 {
			return errors.New("enter a non-negative number")
		}
		if f > 1_000_000 {
			return errors.New("number is too large")
		}
		return nil
	}
	for _, c := range deck.Cards {
		if c == val {
			return nil
		}
	}
	return errors.New("that card is not part of this voting scale")
}

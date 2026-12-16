package domain

// Participant is a player seated at a room.
type Participant struct {
	ID        string
	Name      string
	Vote      string
	TokenHash string
}

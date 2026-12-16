package domain

import "strings"

// IDAlphabet is the character set used for room and participant identifiers.
const IDAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"

// ValidRoomID reports whether id has the shape of a room identifier.
func ValidRoomID(id string) bool {
	return validID(id, 16)
}

// ValidParticipantID reports whether id has the shape of a participant identifier.
func ValidParticipantID(id string) bool {
	return validID(id, 10)
}

func validID(id string, size int) bool {
	if len(id) != size {
		return false
	}
	for i := 0; i < len(id); i++ {
		if !strings.ContainsRune(IDAlphabet, rune(id[i])) {
			return false
		}
	}
	return true
}

// Package system provides the trivial outbound adapters backed by the host
// environment: wall-clock time and cryptographically random identifiers.
package system

import (
	"time"

	"planningpoker/internal/platform"
)

// Clock reports the host wall-clock time.
type Clock struct{}

func (Clock) Now() time.Time { return time.Now() }

// IDGenerator produces opaque, URL-safe identifiers.
type IDGenerator struct{}

func (IDGenerator) NewRoomID() string        { return platform.RandomString(16) }
func (IDGenerator) NewParticipantID() string { return platform.RandomString(10) }

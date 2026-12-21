// Package ports defines the boundary contracts between the application core
// and its driven (outbound) adapters.
package ports

import (
	"context"
	"time"

	"planningpoker/internal/domain"
)

// RoomRepository persists room aggregates.
type RoomRepository interface {
	Save(ctx context.Context, room *domain.Room) error
	Delete(ctx context.Context, ids []string) error
	Load(ctx context.Context, now time.Time) ([]*domain.Room, error)
	Ping(ctx context.Context) error
	Close() error
}

// Clock supplies the current time.
type Clock interface {
	Now() time.Time
}

// IDGenerator produces identifiers for rooms and participants.
type IDGenerator interface {
	NewRoomID() string
	NewParticipantID() string
}

package domain

import "math"

// Role describes whether a participant may cast votes.
type Role string

const (
	RoleVoter   Role = "voter"
	RoleWatcher Role = "watcher"
)

// Vote weight bounds. Weights are relative to one another; the default is 1.
const (
	DefaultWeight = 1.0
	MinWeight     = 0.1
	MaxWeight     = 10.0
)

// Participant is a player seated at a room.
type Participant struct {
	ID        string
	Name      string
	Vote      string
	Weight    float64
	Role      Role
	TokenHash string
}

// NormalizeRole maps unknown or empty roles to a voter.
func NormalizeRole(role string) Role {
	if Role(role) == RoleWatcher {
		return RoleWatcher
	}
	return RoleVoter
}

// IsWatcher reports whether the participant is only observing.
func (p *Participant) IsWatcher() bool {
	return p.Role == RoleWatcher
}

// NormalizeWeight clamps weight into the supported range and rounds it to two
// decimals. Missing or invalid weights fall back to the default.
func NormalizeWeight(weight float64) float64 {
	if math.IsNaN(weight) || math.IsInf(weight, 0) || weight <= 0 {
		return DefaultWeight
	}
	if weight < MinWeight {
		weight = MinWeight
	}
	if weight > MaxWeight {
		weight = MaxWeight
	}
	return math.Round(weight*100) / 100
}

// ValidateWeight reports whether weight is an acceptable vote weight.
func ValidateWeight(weight float64) error {
	if math.IsNaN(weight) || math.IsInf(weight, 0) {
		return errWeightRange
	}
	if weight < MinWeight || weight > MaxWeight {
		return errWeightRange
	}
	return nil
}

type weightError string

func (e weightError) Error() string { return string(e) }

const errWeightRange weightError = "weight must be between 0.1 and 10"

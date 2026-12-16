package domain

import (
	"math"
	"strconv"
	"strings"
)

// Stats summarises the numeric votes in a revealed room.
type Stats struct {
	Average float64 `json:"average"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Count   int     `json:"count"`
}

func computeStats(room *Room) *Stats {
	var values []float64
	for _, p := range room.Participants {
		if p.Vote == "" {
			continue
		}
		if f, err := strconv.ParseFloat(strings.TrimSpace(p.Vote), 64); err == nil {
			if !math.IsNaN(f) && !math.IsInf(f, 0) {
				values = append(values, f)
			}
		}
	}
	if len(values) == 0 {
		return nil
	}
	min, max, sum := values[0], values[0], 0.0
	for _, v := range values {
		sum += v
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	avg := math.Round((sum/float64(len(values)))*100) / 100
	return &Stats{Average: avg, Min: min, Max: max, Count: len(values)}
}

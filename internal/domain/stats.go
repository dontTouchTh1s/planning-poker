package domain

import (
	"math"
	"strconv"
	"strings"
)

// Stats summarises the numeric votes in a revealed room.
type Stats struct {
	Average           float64 `json:"average"`
	UnweightedAverage float64 `json:"unweightedAverage"`
	Min               float64 `json:"min"`
	Max               float64 `json:"max"`
	Count             int     `json:"count"`
	WeightSum         float64 `json:"weightSum"`
}

func computeStats(room *Room) *Stats {
	var values []float64
	weightedSum, weightSum, rawSum := 0.0, 0.0, 0.0
	for _, p := range room.Participants {
		if p.IsWatcher() || p.Vote == "" {
			continue
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(p.Vote), 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			continue
		}
		weight := NormalizeWeight(p.Weight)
		values = append(values, f)
		rawSum += f
		weightedSum += f * weight
		weightSum += weight
	}
	if len(values) == 0 || weightSum == 0 {
		return nil
	}
	min, max := values[0], values[0]
	for _, v := range values {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	count := float64(len(values))
	return &Stats{
		Average:           math.Round((weightedSum/weightSum)*100) / 100,
		UnweightedAverage: math.Round((rawSum/count)*100) / 100,
		Min:               min,
		Max:               max,
		Count:             len(values),
		WeightSum:         math.Round(weightSum*100) / 100,
	}
}

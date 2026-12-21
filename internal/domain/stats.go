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
	StdDev            float64 `json:"stdDev"`
	Confidence        float64 `json:"confidence"`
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
	mean := rawSum / count
	var sumSquares float64
	for _, v := range values {
		diff := v - mean
		sumSquares += diff * diff
	}
	stdDev := math.Sqrt(sumSquares / count)
	confidence := 1.0
	if count > 1 {
		if mean > 0 {
			confidence = 1 - stdDev/mean
		} else if stdDev > 0 {
			confidence = 0
		}
	}
	if confidence < 0 {
		confidence = 0
	}
	if confidence > 1 {
		confidence = 1
	}
	return &Stats{
		Average:           math.Round((weightedSum/weightSum)*100) / 100,
		UnweightedAverage: math.Round(mean*100) / 100,
		Min:               min,
		Max:               max,
		Count:             len(values),
		WeightSum:         math.Round(weightSum*100) / 100,
		StdDev:            math.Round(stdDev*100) / 100,
		Confidence:        math.Round(confidence*100) / 100,
	}
}

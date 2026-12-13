package search

import "time"

type Hit struct {
	ID    string
	Score float64 //nolint:forbidigo // a relevance rank, not an exact value
}

type Target struct {
	Vector  []float32 //nolint:forbidigo // embedding components are not money or exact values
	SavedAt time.Time
}

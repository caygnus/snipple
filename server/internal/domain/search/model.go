package search

import "time"

type Hit struct {
	ID    string
	Score float64
}

type Target struct {
	Vector  []float32
	SavedAt time.Time
}

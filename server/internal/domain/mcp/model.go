package mcp

import "time"

type Save struct {
	ID, URL, Platform, Kind             string
	AuthorName, AuthorHandle, AuthorURL string
	SavedAt                             time.Time
	Title, Summary, Note                string
	Tags                                []string
	KeyPoints, Structured               []byte
	Caption, SourceSummary, Transcript  string
	OCRText, PageText                   string
}

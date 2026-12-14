package pipeline

import (
	"encoding/json"

	"github.com/google/uuid"
)

type Item struct {
	ID                                                  string
	UserID                                              uuid.UUID
	Platform, Source, Status, Depth                     string
	Title, Language, Caption, SourceSummary, PageText   string
	AuthorName, AuthorHandle, Community, SiteName, Note string
	Summary, SummaryOriginal, OCRText, UnderstoodDepth  string
	Transcript                                          *string
	AudioSeconds                                        *int
	SavesCharged, AudioCharged                          bool
	SourceTags, Tags                                    []string
}

type Transcript struct {
	Text, Language string
	Seconds        int
}

type Understood struct {
	Title, Summary, Language, ContentType, Depth string
	SummaryOriginal, OCRText                     *string
	KeyPoints                                    json.RawMessage
	Structured                                   json.RawMessage
	Tags                                         []string
}

type Saved struct {
	Title, Summary, SummaryOriginal, OCRText string
	Tags                                     []string
}

package items

import (
	"context"
	"encoding/json"
	"time"

	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/sources"
)

type BulkAction string

const (
	BulkArchive BulkAction = "archive"
	BulkRestore BulkAction = "restore"
	BulkRemind  BulkAction = "remind"
	BulkMove    BulkAction = "move"
)

type RecordStatus string

const (
	RecordActive   RecordStatus = "active"
	RecordArchived RecordStatus = "archived"
)

type Card struct {
	ID           string
	URL          string
	Platform     string
	Kind         sources.Kind
	Author       *sources.Author
	SavedAt      time.Time
	OpenedAt     *time.Time
	Title        string
	Summary      string
	Tags         []string
	ThumbnailURL string
	Sensitive    bool
	Status       string
	Depth        string
	Note         string
	SourceGoneAt *time.Time
}

type PostColumns struct {
	ExternalID      string                 `json:"external_id,omitempty"`
	Kind            sources.Kind           `json:"kind,omitempty"`
	Subtype         sources.Subtype        `json:"subtype,omitempty"`
	Title           string                 `json:"title,omitempty"`
	Caption         string                 `json:"caption,omitempty"`
	TextPartial     bool                   `json:"text_partial"`
	SourceSummary   string                 `json:"source_summary,omitempty"`
	Language        string                 `json:"language,omitempty"`
	SourceTags      []string               `json:"source_tags,omitempty"`
	AuthorName      string                 `json:"author_name,omitempty"`
	AuthorHandle    string                 `json:"author_handle,omitempty"`
	AuthorURL       string                 `json:"author_url,omitempty"`
	AuthorExtID     string                 `json:"author_ext_id,omitempty"`
	AuthorAvatarURL string                 `json:"author_avatar_url,omitempty"`
	Community       string                 `json:"community,omitempty"`
	SiteName        string                 `json:"site_name,omitempty"`
	PublishedAt     *time.Time             `json:"published_at,omitempty"`
	EditedAt        *time.Time             `json:"edited_at,omitempty"`
	SavedAt         *time.Time             `json:"saved_at,omitempty"`
	Sensitive       bool                   `json:"sensitive"`
	Note            string                 `json:"note,omitempty"`
	Transcript      string                 `json:"transcript,omitempty"`
	ThumbnailURL    string                 `json:"thumbnail_url,omitempty"`
	MediaHints      []sources.MediaHint    `json:"media_hints,omitempty"`
	CaptionHints    []sources.CaptionTrack `json:"caption_hints,omitempty"`
	Relations       *Relations             `json:"relations,omitempty"`
	Extra           map[string]any         `json:"extra,omitempty"`
}

type Relations struct {
	Card      *sources.LinkCard `json:"card,omitempty"`
	Quote     *sources.PostRef  `json:"quote,omitempty"`
	InReplyTo *sources.PostRef  `json:"in_reply_to,omitempty"`
}

type NewItem struct {
	ID, URL, CanonicalURL, Platform, Source string
	Columns                                 PostColumns
}

type Existing struct {
	ID, Status, Title string
	RecordStatus      RecordStatus
	HasText           bool
}

type Detail struct {
	Card

	CanonicalURL, Source, ExternalID string
	PublishedAt, EditedAt            *time.Time
	Extra                            map[string]any
	SummaryOriginal, Language        string
	KeyPoints                        []string
	ContentType                      string
	Structured                       json.RawMessage
	Caption, PageText, Transcript    string
	OCRText, Error                   string
	CreatedAt                        time.Time
	Subtype                          sources.Subtype
	SourceSummary                    string
	SourceTags                       []string
	Community, SiteName              string
	TextPartial, Processed           bool
	Relations                        Relations
	Folders                          []Folder
	Related                          []Card
}

type Folder struct {
	ID, Name, Origin string
}

type Filter struct {
	Platforms    []string
	Author, Tag  string
	CollectionID string
	From, To     *time.Time
}

type OpenState string

const (
	Opened   OpenState = "opened"
	Unopened OpenState = "unopened"
)

type ListFilter struct {
	types.BaseFilter
	Filter

	Statuses  []string
	OpenState OpenState
}

type DeepenTarget struct {
	ID, Platform, Depth, Status string
}

func ColumnsOf(p sources.SavedPost) PostColumns {
	c := PostColumns{
		ExternalID: p.ExternalID, Kind: p.Kind, Subtype: p.Subtype, Title: p.Title, Caption: p.Text,
		TextPartial: p.TextPartial, SourceSummary: p.Summary, Language: p.Language, SourceTags: p.Tags,
		Community: p.Community, SiteName: p.SiteName, PublishedAt: p.PublishedAt, EditedAt: p.EditedAt,
		SavedAt: p.SavedAt, Sensitive: p.Sensitive, Note: p.Note, Transcript: p.Transcript,
		MediaHints: p.Media, CaptionHints: p.Captions, Extra: p.Extra,
	}

	if a := p.Author; a != nil {
		c.AuthorName, c.AuthorHandle, c.AuthorURL, c.AuthorExtID, c.AuthorAvatarURL = a.Name, a.Handle, a.URL, a.ID, a.AvatarURL
	}

	if p.Card != nil || p.Quote != nil || p.InReplyTo != nil {
		c.Relations = &Relations{Card: p.Card, Quote: p.Quote, InReplyTo: p.InReplyTo}
	}

	return c
}

type Repository interface {
	List(ctx context.Context, f ListFilter) (*types.Page[Card], error)
	Count(ctx context.Context, f ListFilter) (int, error)
	Detail(ctx context.Context, id string) (*Detail, error)
	HasEmbedding(ctx context.Context, id string) (bool, error)

	Insert(ctx context.Context, n NewItem) (inserted *Card, duplicate bool, err error)
	LockByCanonicalURL(ctx context.Context, canonicalURL string) (*Existing, error)
	Fill(ctx context.Context, id string, c PostColumns, restore, requeue bool) (*Card, error)
	RequireFolder(ctx context.Context, id string) error
	LinkFolders(ctx context.Context, itemID string, folderIDs, names []string) error

	UpdateNote(ctx context.Context, id, note string) (*Card, error)
	Open(ctx context.Context, id string) (*Card, error)
	Archive(ctx context.Context, id string) error
	SetRecordStatus(ctx context.Context, ids []string, from, to RecordStatus) (int, error)
	MoveToFolder(ctx context.Context, folderID string, ids []string) (int, error)
	AddReminders(ctx context.Context, itemIDs []string, dueAt time.Time) (reminderIDs []string, err error)

	LockDeepenTargets(ctx context.Context, ids []string) ([]DeepenTarget, error)
	MarkDeepenQueued(ctx context.Context, id string) error
}

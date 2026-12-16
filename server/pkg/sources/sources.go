package sources

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const Format = "snipple.post.v1"

type Kind string

type Subtype string

const (
	KindPost     Kind = "post"
	KindComment  Kind = "comment"
	KindArticle  Kind = "article"
	KindVideo    Kind = "video"
	KindImage    Kind = "image"
	KindAudio    Kind = "audio"
	KindDocument Kind = "document"
	KindLink     Kind = "link"
	KindText     Kind = "text"
)

var ErrNoMetadata = errors.New("sources: no metadata available")

type Author struct {
	ID        string `json:"id,omitempty" maxLength:"200" doc:"The platform's stable account id."`
	Name      string `json:"name,omitempty" maxLength:"300"`
	Handle    string `json:"handle,omitempty" maxLength:"100"`
	URL       string `json:"url,omitempty" maxLength:"2048"`
	AvatarURL string `json:"avatar_url,omitempty" maxLength:"2048" doc:"A fetch hint; only the fetcher loads it."`
}

type MediaHint struct {
	Kind         Kind    `json:"kind" enum:"video,audio,image,document"`
	URL          string  `json:"url" maxLength:"2048" doc:"A fetch hint: may expire, never shown to users, fetched only by the fetcher."`
	ID           string  `json:"id,omitempty" maxLength:"200"`
	Alt          string  `json:"alt,omitempty" maxLength:"2000"`
	MimeType     string  `json:"mime_type,omitempty" maxLength:"100"`
	Width        int     `json:"width,omitempty" minimum:"1"`
	Height       int     `json:"height,omitempty" minimum:"1"`
	Duration     float64 `json:"duration,omitempty" minimum:"0" doc:"Seconds."` //nolint:forbidigo // the snipple.post.v1 format carries fractional seconds
	ThumbnailURL string  `json:"thumbnail_url,omitempty" maxLength:"2048"`
}

type CaptionTrack struct {
	URL      string `json:"url" maxLength:"2048"`
	Language string `json:"language,omitempty" maxLength:"35" doc:"BCP 47."`
	Auto     bool   `json:"auto,omitempty"`
}

type LinkCard struct {
	URL         string `json:"url" maxLength:"2048"`
	Title       string `json:"title,omitempty" maxLength:"500"`
	Description string `json:"description,omitempty" maxLength:"2000"`
	ImageURL    string `json:"image_url,omitempty" maxLength:"2048"`
}

type PostRef struct {
	URL         string         `json:"url" maxLength:"2048"`
	Platform    string         `json:"platform,omitempty" pattern:"^[a-z0-9][a-z0-9-]{0,39}$"`
	ExternalID  string         `json:"external_id,omitempty" maxLength:"200"`
	Kind        Kind           `json:"kind,omitempty" pattern:"^[a-z][a-z0-9_-]{0,29}$"`
	Subtype     Subtype        `json:"subtype,omitempty" pattern:"^[a-z][a-z0-9_-]{0,29}$"`
	Title       string         `json:"title,omitempty" maxLength:"500"`
	Text        string         `json:"text,omitempty" maxLength:"200000"`
	TextPartial bool           `json:"text_partial,omitempty"`
	Summary     string         `json:"summary,omitempty" maxLength:"2000"`
	Language    string         `json:"language,omitempty" maxLength:"35"`
	Tags        []string       `json:"tags,omitempty" maxItems:"50" maxLength:"100"`
	Author      *Author        `json:"author,omitempty"`
	Community   string         `json:"community,omitempty" maxLength:"200"`
	SiteName    string         `json:"site_name,omitempty" maxLength:"200"`
	PublishedAt *time.Time     `json:"published_at,omitempty"`
	EditedAt    *time.Time     `json:"edited_at,omitempty"`
	Sensitive   bool           `json:"sensitive,omitempty"`
	Media       []MediaHint    `json:"media,omitempty" maxItems:"20"`
	Transcript  string         `json:"transcript,omitempty" maxLength:"200000"`
	Captions    []CaptionTrack `json:"captions,omitempty" maxItems:"10"`
	Card        *LinkCard      `json:"card,omitempty"`
	Extra       map[string]any `json:"extra,omitempty"`
}

//lint:long-comment the SavedPost rules are the format's schema description, kept in one place
type SavedPost struct {
	URL         string         `json:"url" maxLength:"2048"`
	Platform    string         `json:"platform,omitempty" pattern:"^[a-z0-9][a-z0-9-]{0,39}$"`
	ExternalID  string         `json:"external_id,omitempty" maxLength:"200"`
	Kind        Kind           `json:"kind,omitempty" pattern:"^[a-z][a-z0-9_-]{0,29}$"`
	Subtype     Subtype        `json:"subtype,omitempty" pattern:"^[a-z][a-z0-9_-]{0,29}$"`
	Title       string         `json:"title,omitempty" maxLength:"500"`
	Text        string         `json:"text,omitempty" maxLength:"200000"`
	TextPartial bool           `json:"text_partial,omitempty"`
	Summary     string         `json:"summary,omitempty" maxLength:"2000"`
	Language    string         `json:"language,omitempty" maxLength:"35"`
	Tags        []string       `json:"tags,omitempty" maxItems:"50" maxLength:"100"`
	Author      *Author        `json:"author,omitempty"`
	Community   string         `json:"community,omitempty" maxLength:"200"`
	SiteName    string         `json:"site_name,omitempty" maxLength:"200"`
	PublishedAt *time.Time     `json:"published_at,omitempty"`
	EditedAt    *time.Time     `json:"edited_at,omitempty"`
	SavedAt     *time.Time     `json:"saved_at,omitempty"`
	Sensitive   bool           `json:"sensitive,omitempty"`
	Note        string         `json:"note,omitempty" maxLength:"5000"`
	Collections []string       `json:"collections,omitempty" maxItems:"20" maxLength:"100"`
	Media       []MediaHint    `json:"media,omitempty" maxItems:"20"`
	Transcript  string         `json:"transcript,omitempty" maxLength:"200000"`
	Captions    []CaptionTrack `json:"captions,omitempty" maxItems:"10"`
	Card        *LinkCard      `json:"card,omitempty"`
	Quote       *PostRef       `json:"quote,omitempty"`
	InReplyTo   *PostRef       `json:"in_reply_to,omitempty"`
	Extra       map[string]any `json:"extra,omitempty"`
}

type Info struct {
	Slug     string
	Name     string
	Icon     []byte
	HasMedia bool
}

type Adapter interface {
	Info() Info
	Match(u *url.URL) bool
	Canonical(u *url.URL) (externalID, canonical string, needsResolve bool, err error)
}

type ExportParser interface {
	Detect(name string, head []byte) bool
	Parse(ctx context.Context, files fs.FS, emit func(SavedPost) error) error
}

type MetadataSource interface {
	Lookup(ctx context.Context, hc *http.Client, posts []SavedPost) ([]SavedPost, error)
}

type FetchPolicy interface {
	Pace() (minDelay, maxDelay time.Duration)
	Blocked(stderr string) bool
	Extractors() []string
}

type FetchMapper interface {
	MapFetch(base SavedPost, entries []json.RawMessage) (SavedPost, error)
}

func Host(u *url.URL) string {
	h := strings.ToLower(u.Hostname())
	for _, p := range []string{"www.", "m.", "mobile."} {
		h = strings.TrimPrefix(h, p)
	}

	return h
}

type Config struct {
	YouTubeAPIKey string
}

type Policy struct {
	MinDelay, MaxDelay time.Duration
	BlockedBy          []string
	Names              []string
}

//nolint:revive,gocritic // the pair is fixed by sources.FetchPolicy
func (p Policy) Pace() (time.Duration, time.Duration) { return p.MinDelay, p.MaxDelay }

func (p Policy) Extractors() []string { return p.Names }

func (p Policy) Blocked(stderr string) bool {
	low := strings.ToLower(stderr)
	for _, s := range p.BlockedBy {
		if strings.Contains(low, strings.ToLower(s)) {
			return true
		}
	}

	return false
}

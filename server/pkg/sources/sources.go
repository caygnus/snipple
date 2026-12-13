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

// Known kinds; kind is an open slug, so unknown values stay valid.
const (
	KindPost     = "post"
	KindComment  = "comment"
	KindArticle  = "article"
	KindVideo    = "video"
	KindImage    = "image"
	KindAudio    = "audio"
	KindDocument = "document"
	KindLink     = "link"
	KindText     = "text"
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
	Kind         string  `json:"kind" enum:"video,audio,image,document"`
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
	Kind        string         `json:"kind,omitempty" pattern:"^[a-z][a-z0-9_-]{0,29}$"`
	Subtype     string         `json:"subtype,omitempty" pattern:"^[a-z][a-z0-9_-]{0,29}$"`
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

// The only shape that enters the backend (format snipple.post.v1); only url is required.
// The rules below are docs/research/savedpost-shape.md section 4:
//
//lint:long-comment the SavedPost rules are the format's schema description, kept in one place
type SavedPost struct {
	URL         string         `json:"url" maxLength:"2048"`
	Platform    string         `json:"platform,omitempty" pattern:"^[a-z0-9][a-z0-9-]{0,39}$"`
	ExternalID  string         `json:"external_id,omitempty" maxLength:"200"`
	Kind        string         `json:"kind,omitempty" pattern:"^[a-z][a-z0-9_-]{0,29}$"`
	Subtype     string         `json:"subtype,omitempty" pattern:"^[a-z][a-z0-9_-]{0,29}$"`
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

// HasMedia is false for text-first sources, so core never names a platform.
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

// Field meanings differ per extractor, so each adapter maps yt-dlp entries itself.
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

// The block never reads Snipple config; the host passes what it needs.
type Config struct {
	YouTubeAPIKey string
}

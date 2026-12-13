// Package sources is the platform-neutral data layer: the SavedPost format,
// per-platform URL adapters and the registry that picks one for a URL.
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

// Format names the SavedPost version carried by imports and the API.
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

// ErrNoMetadata is returned by a MetadataSource that cannot help, so callers fall back to the fetcher.
var ErrNoMetadata = errors.New("sources: no metadata available")

// Author is who wrote a post.
type Author struct {
	ID        string `json:"id,omitempty" maxLength:"200" doc:"The platform's stable account id."`
	Name      string `json:"name,omitempty" maxLength:"300"`
	Handle    string `json:"handle,omitempty" maxLength:"100"`
	URL       string `json:"url,omitempty" maxLength:"2048"`
	AvatarURL string `json:"avatar_url,omitempty" maxLength:"2048" doc:"A fetch hint; only the fetcher loads it."`
}

// MediaHint points at one media item; its URL is a fetch hint that may expire.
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

// CaptionTrack is a caption file; a post with usable captions skips paid transcription.
type CaptionTrack struct {
	URL      string `json:"url" maxLength:"2048"`
	Language string `json:"language,omitempty" maxLength:"35" doc:"BCP 47."`
	Auto     bool   `json:"auto,omitempty"`
}

// LinkCard is a link preview; apps show it as text only.
type LinkCard struct {
	URL         string `json:"url" maxLength:"2048"`
	Title       string `json:"title,omitempty" maxLength:"500"`
	Description string `json:"description,omitempty" maxLength:"2000"`
	ImageURL    string `json:"image_url,omitempty" maxLength:"2048"`
}

// PostRef is a SavedPost without quote, in_reply_to, collections, note and saved_at: one level of nesting only.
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

// SavedPost (format snipple.post.v1) is the only shape that enters the backend; only url is required.
// A-03 generates the OpenAPI schema from it. The rules below are docs/research/savedpost-shape.md section 4:
// 1. external_id is the platform's most durable id (instagram shortcode, tiktok video id, x original post id,
// youtube 11-char id, reddit t3_/t1_ fullname, linkedin urn:li:activity:<id>); dedupe stays on canonical url.
// 2. text is plain text (raw HTML may go in extra.html); text_partial marks a truncated one.
// 3. Times are RFC 3339; zone-less times are read as UTC; a missing saved_at becomes the server's receive time.
// 4. title is the source's own title only; an empty one is filled later by the pipeline.
// 5. A repost is saved as the original (reposter in extra.reposted_by); a carousel is one post with media[].
// 6. media[].url, captions[].url and author.avatar_url are fetch hints, fetched only by the fetcher.
// 7. tags are the author's hashtags without '#'; a user's own labels from other apps go in collections.
// 8. summary is the source's own excerpt, never Snipple's AI summary.
// 9. extra keys: counts, mentions, location, chapters, music, reposted_by, thread, content_warning, html, activity_urn.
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

// Info describes an adapter; HasMedia is false for text-first sources so core never names a platform.
type Info struct {
	Slug     string
	Name     string
	Icon     []byte
	HasMedia bool
}

// Adapter owns one platform's URL rules.
type Adapter interface {
	Info() Info
	Match(u *url.URL) bool
	Canonical(u *url.URL) (externalID, canonical string, needsResolve bool, err error)
}

// ExportParser turns a platform's official export into SavedPosts (Lane 2).
type ExportParser interface {
	Detect(name string, head []byte) bool
	Parse(ctx context.Context, files fs.FS, emit func(SavedPost) error) error
}

// MetadataSource fills posts from an official endpoint in batches, or returns ErrNoMetadata.
type MetadataSource interface {
	Lookup(ctx context.Context, hc *http.Client, posts []SavedPost) ([]SavedPost, error)
}

// FetchPolicy tells the fetcher how to pace and recognize blocks on this platform.
type FetchPolicy interface {
	Pace() (minDelay, maxDelay time.Duration)
	Blocked(stderr string) bool
	Extractors() []string
}

// FetchMapper maps yt-dlp entries to a SavedPost, since field meanings differ per extractor.
type FetchMapper interface {
	MapFetch(base SavedPost, entries []json.RawMessage) (SavedPost, error)
}

// Host is the lowercase host of u without a www., m. or mobile. prefix.
func Host(u *url.URL) string {
	h := strings.ToLower(u.Hostname())
	for _, p := range []string{"www.", "m.", "mobile."} {
		h = strings.TrimPrefix(h, p)
	}

	return h
}

// Config is everything the block needs from its host; the block never reads Snipple config.
type Config struct {
	YouTubeAPIKey string
}

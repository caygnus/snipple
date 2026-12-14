package fetch

import (
	"context"
	"encoding/json"
	"time"
)

type Want string

const (
	WantMetadata Want = "metadata"
	WantMedia    Want = "media"
)

type ErrorCode string

const (
	ErrInvalidURL       ErrorCode = "invalid_url"
	ErrUnsupported      ErrorCode = "unsupported"
	ErrGone             ErrorCode = "gone"
	ErrPrivate          ErrorCode = "private"
	ErrTooLarge         ErrorCode = "too_large"
	ErrNoText           ErrorCode = "no_text"
	ErrTimeout          ErrorCode = "timeout"
	ErrFetchFailed      ErrorCode = "fetch_failed"
	ErrUnsupportedMedia ErrorCode = "unsupported_media"
)

type BlockReason string

const (
	BlockPlatform    BlockReason = "platform_block"
	BlockRateLimited BlockReason = "rate_limited"
)

type RunFunc func(ctx context.Context, name string, args ...string) (stdout, stderr []byte, err error)

type Tools struct {
	YtDlp   string
	FFmpeg  string
	FFprobe string
	Run     RunFunc
}

type Config struct {
	ServiceURL string
	ProxyURL   string
	MediaDir   string
	Tools      Tools
}

type FetchRequest struct {
	URL    string `json:"url"`
	Want   Want   `json:"want"`
	ItemID string `json:"item_id"`
}

type FetchResponse struct {
	FinalURL        string            `json:"final_url"`
	Platform        string            `json:"platform"`
	Kind            string            `json:"kind"`
	Entries         []json.RawMessage `json:"entries"`
	Page            *Page             `json:"page,omitempty"`
	DurationSeconds int               `json:"duration_seconds"`
	PageText        string            `json:"page_text"`
	AudioFile       string            `json:"audio_file"`
	FrameFiles      []string          `json:"frame_files"`
	Blocked         bool              `json:"blocked"`
	BlockReason     BlockReason       `json:"block_reason"`
	Error           ErrorCode         `json:"error"`
}

type Page struct {
	Title       string     `json:"title"`
	Byline      string     `json:"byline"`
	Excerpt     string     `json:"excerpt"`
	SiteName    string     `json:"site_name"`
	Language    string     `json:"language"`
	ImageURL    string     `json:"image_url"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	ModifiedAt  *time.Time `json:"modified_at,omitempty"`
	TextPartial bool       `json:"text_partial"`
}

type CaptionRequest struct {
	URL    string `json:"url"`
	ItemID string `json:"item_id"`
}

type CaptionResponse struct {
	Text  string    `json:"text"`
	Error ErrorCode `json:"error,omitempty"`
}

type PrepareRequest struct {
	ItemID string `json:"item_id"`
}

type PrepareResponse struct {
	DurationSeconds int       `json:"duration_seconds"`
	Truncated       bool      `json:"truncated"`
	Error           ErrorCode `json:"error,omitempty"`
}

type ResolveRequest struct {
	URL string `json:"url"`
}

type ResolveResponse struct {
	FinalURL string    `json:"final_url"`
	Error    ErrorCode `json:"error,omitempty"`
}

type Target struct {
	Platform   string
	HasMedia   bool
	Extractors []string
	Blocked    func(stderr string) bool
}

type Resolver interface {
	Target(rawURL string) (Target, error)
	Final(location string) bool
}

// Package dto is the HTTP contract: request and response types, operations, errors
// and the SavedPost JSON Schema. api/openapi.yaml is generated from it.
package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/caygnus/snipple/server/pkg/sources"
)

// PlatformInfo is one registered adapter; icon_url points at /platform-icons/{slug}.svg.
type PlatformInfo struct {
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	IconURL string `json:"icon_url"`
}

// ItemCard is an item as a list shows it. opened_at is null until the item is opened.
type ItemCard struct {
	ID           uuid.UUID       `json:"id" format:"uuid"`
	URL          string          `json:"url"`
	Platform     string          `json:"platform" pattern:"^[a-z0-9][a-z0-9-]{0,39}$"`
	Kind         string          `json:"kind,omitempty"`
	Author       *sources.Author `json:"author,omitempty"`
	SavedAt      time.Time       `json:"saved_at"`
	OpenedAt     *time.Time      `json:"opened_at" nullable:"true"`
	Title        string          `json:"title,omitempty"`
	Summary      string          `json:"summary,omitempty"`
	Tags         []string        `json:"tags"`
	ThumbnailURL string          `json:"thumbnail_url,omitempty"`
	Sensitive    bool            `json:"sensitive"`
	Status       string          `json:"status" enum:"queued,fetching,processing,ready,failed,needs_retry,over_quota,blocked"`
	Depth        string          `json:"depth" enum:"text,full"`
	Note         string          `json:"note,omitempty"`
	SourceGoneAt *time.Time      `json:"source_gone_at,omitempty" doc:"Set when the original was deleted or made private after the save."`
}

// Structured is what the pipeline pulled out of an item.
type Structured struct {
	Kind   string `json:"kind" enum:"recipe,place,product,tool,other"`
	Recipe *struct {
		Ingredients []string `json:"ingredients"`
		Steps       []string `json:"steps"`
	} `json:"recipe,omitempty"`
	Places []struct {
		Name    string `json:"name"`
		Address string `json:"address,omitempty"`
		City    string `json:"city,omitempty"`
		Country string `json:"country,omitempty"`
	} `json:"places,omitempty"`
	Products []struct {
		Name  string `json:"name"`
		Brand string `json:"brand,omitempty"`
		Price string `json:"price,omitempty"`
		URL   string `json:"url,omitempty"`
	} `json:"products,omitempty"`
	Tools []struct {
		Name string `json:"name"`
		URL  string `json:"url,omitempty"`
	} `json:"tools,omitempty"`
}

// FolderRef is a folder an item sits in.
type FolderRef struct {
	ID     uuid.UUID `json:"id" format:"uuid"`
	Name   string    `json:"name"`
	Origin string    `json:"origin" enum:"user,auto,import"`
}

// Item is ItemCard plus everything the pipeline and the SavedPost fields hold.
type Item struct {
	ItemCard

	CanonicalURL    string            `json:"canonical_url"`
	Source          string            `json:"source" enum:"app,extension,telegram,import"`
	ExternalID      string            `json:"external_id,omitempty"`
	PublishedAt     *time.Time        `json:"published_at,omitempty"`
	Extra           map[string]any    `json:"extra,omitempty"`
	SummaryOriginal string            `json:"summary_original,omitempty"`
	KeyPoints       []string          `json:"key_points"`
	Language        string            `json:"language,omitempty"`
	ContentType     string            `json:"content_type,omitempty"`
	Structured      *Structured       `json:"structured,omitempty"`
	Caption         string            `json:"caption,omitempty"`
	PageText        string            `json:"page_text,omitempty"`
	Transcript      string            `json:"transcript,omitempty"`
	OCRText         string            `json:"ocr_text,omitempty"`
	Error           string            `json:"error,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
	Collections     []FolderRef       `json:"collections"`
	Subtype         string            `json:"subtype,omitempty"`
	SourceSummary   string            `json:"source_summary,omitempty"`
	SourceTags      []string          `json:"source_tags"`
	Community       string            `json:"community,omitempty"`
	SiteName        string            `json:"site_name,omitempty"`
	EditedAt        *time.Time        `json:"edited_at,omitempty"`
	TextPartial     bool              `json:"text_partial"`
	Card            *sources.LinkCard `json:"card,omitempty"`
	Quote           *sources.PostRef  `json:"quote,omitempty"`
	InReplyTo       *sources.PostRef  `json:"in_reply_to,omitempty"`
}

// ItemDetail is an item with its three nearest earlier saves; related is [] until it has an embedding.
type ItemDetail struct {
	Item

	Related []ItemCard `json:"related"`
}

// CreateItemRequest embeds SavedPost so its fields flatten into one schema and a bare SavedPost is a valid body.
type CreateItemRequest struct {
	sources.SavedPost

	Source       string     `json:"source,omitempty" enum:"app,extension,telegram" default:"app"`
	ThumbnailURL string     `json:"thumbnail_url,omitempty" maxLength:"2048"`
	CollectionID *uuid.UUID `json:"collection_id,omitempty" format:"uuid"`
}

// CreateItemResponse says what the save did.
type CreateItemResponse struct {
	Item      ItemCard `json:"item"`
	Duplicate bool     `json:"duplicate"`
	Requeued  bool     `json:"requeued"`
	Restored  bool     `json:"restored"`
}

// Filters narrow a search or an ask.
type Filters struct {
	Platforms    []string   `json:"platforms,omitempty" pattern:"^[a-z0-9][a-z0-9-]{0,39}$"`
	Author       string     `json:"author,omitempty" doc:"Matches an author's name or handle."`
	CollectionID *uuid.UUID `json:"collection_id,omitempty" format:"uuid"`
	Tag          string     `json:"tag,omitempty"`
	From         *time.Time `json:"from,omitempty"`
	To           *time.Time `json:"to,omitempty"`
}

// SearchResult is one hit.
type SearchResult struct {
	Item  ItemCard `json:"item"`
	Score float64  `json:"score"`
}

// SearchResponse is the hits and the mode that produced them.
type SearchResponse struct {
	Results           []SearchResult `json:"results"`
	ModeUsed          string         `json:"mode_used" enum:"keyword,embedding,hybrid,rerank"`
	FellBackToKeyword bool           `json:"fell_back_to_keyword"`
}

// Citation ties an answer's [n] to an item.
type Citation struct {
	N    int      `json:"n"`
	Item ItemCard `json:"item"`
}

// AskResponse is an answer with citations, or fallback results when it could not answer.
type AskResponse struct {
	Answer          string     `json:"answer"`
	Citations       []Citation `json:"citations"`
	FallbackResults []ItemCard `json:"fallback_results"`
	FellBack        bool       `json:"fell_back"`
	OverQuota       bool       `json:"over_quota"`
}

// Import is one uploaded export and how far it got.
type Import struct {
	ID         uuid.UUID  `json:"id" format:"uuid"`
	Platform   string     `json:"platform" pattern:"^[a-z0-9][a-z0-9-]{0,39}$" doc:"The detected adapter slug, or snipple for a SavedPost file."`
	Format     string     `json:"format" doc:"<slug>-export for an official export, or snipple.post.v1."`
	Filename   string     `json:"filename"`
	Status     string     `json:"status" enum:"uploaded,parsing,running,done,failed"`
	Total      int        `json:"total"`
	Searchable int        `json:"searchable"`
	Waiting    int        `json:"waiting"`
	Failed     int        `json:"failed"`
	Error      string     `json:"error,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

// Collection is a folder; apps label it "Folder".
type Collection struct {
	ID         uuid.UUID `json:"id" format:"uuid"`
	Name       string    `json:"name" minLength:"1" maxLength:"100"`
	Origin     string    `json:"origin" enum:"user,auto,import"`
	ItemCount  int       `json:"item_count"`
	PublicSlug string    `json:"public_slug,omitempty"`
	PublicURL  string    `json:"public_url,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// OutcomeItem is one line of a shopping list or one stop on a map; fields of the other kind are omitted.
type OutcomeItem struct {
	Name       string      `json:"name"`
	Quantities []string    `json:"quantities,omitempty" doc:"Shopping list only; [] when none."`
	ItemIDs    []uuid.UUID `json:"item_ids,omitempty" format:"uuid" doc:"Shopping list only."`
	Address    string      `json:"address,omitempty" doc:"Map only."`
	ItemID     *uuid.UUID  `json:"item_id,omitempty" format:"uuid" doc:"Map only."`
}

// FolderOutcome is what a folder's items add up to.
type FolderOutcome struct {
	Kind     string        `json:"kind" enum:"shopping_list,map"`
	Items    []OutcomeItem `json:"items"`
	MapsURLs []string      `json:"maps_urls" doc:"[] for a shopping list; each URL has at most 9 waypoints for a map."`
}

// Reminder is an item due back.
type Reminder struct {
	ID     uuid.UUID  `json:"id" format:"uuid"`
	Item   ItemCard   `json:"item"`
	DueAt  time.Time  `json:"due_at"`
	SentAt *time.Time `json:"sent_at,omitempty"`
}

// Digest is one weekly digest.
type Digest struct {
	ID     uuid.UUID  `json:"id" format:"uuid"`
	SentAt time.Time  `json:"sent_at"`
	Items  []ItemCard `json:"items"`
}

// UsageLimits are the plan's caps; -1 is unlimited.
type UsageLimits struct {
	Saves        int `json:"saves"`
	AudioSeconds int `json:"audio_seconds"`
	Asks         int `json:"asks"`
}

// Usage is this month's use.
type Usage struct {
	Month        string      `json:"month" pattern:"^\\d{4}-\\d{2}$" doc:"YYYY-MM."`
	Saves        int         `json:"saves"`
	AudioSeconds int         `json:"audio_seconds"`
	Asks         int         `json:"asks"`
	AITokens     int         `json:"ai_tokens"`
	Limits       UsageLimits `json:"limits"`
}

// DigestSettings is when the weekly digest goes out.
type DigestSettings struct {
	Enabled bool `json:"enabled"`
	Day     int  `json:"day" minimum:"0" maximum:"6" doc:"0 is Sunday."`
	Hour    int  `json:"hour" minimum:"0" maximum:"23"`
}

// Me is the signed-in user.
type Me struct {
	ID             uuid.UUID      `json:"id" format:"uuid"`
	Email          string         `json:"email,omitempty"`
	Timezone       string         `json:"timezone"`
	Digest         DigestSettings `json:"digest"`
	Plan           string         `json:"plan" enum:"free,paid"`
	Usage          Usage          `json:"usage"`
	TelegramLinked bool           `json:"telegram_linked"`
	ShareUsageData bool           `json:"share_usage_data"`
	AutoFile       bool           `json:"auto_file"`
}

// ServerConfig is what a client needs before it signs in; the PostHog fields are absent when off.
type ServerConfig struct {
	SupabaseURL         string `json:"supabase_url"`
	SupabaseAnonKey     string `json:"supabase_anon_key"`
	WebAppURL           string `json:"web_app_url"`
	BillingEnabled      bool   `json:"billing_enabled"`
	UpgradeEnabled      bool   `json:"upgrade_enabled"`
	PushEnabled         bool   `json:"push_enabled"`
	TelegramBotUsername string `json:"telegram_bot_username,omitempty"`
	MCPURL              string `json:"mcp_url"`
	Version             string `json:"version"`
	PostHogKey          string `json:"posthog_key,omitempty"`
	PostHogHost         string `json:"posthog_host,omitempty"`
	PlayURL             string `json:"play_url,omitempty" doc:"The Google Play listing (config key android.play_url); empty when unset."`
}

// TelegramLinkCode links a Telegram chat to the account.
type TelegramLinkCode struct {
	Code      string    `json:"code" pattern:"^[A-Z2-9]{8}$"`
	DeepLink  string    `json:"deep_link"`
	ExpiresAt time.Time `json:"expires_at"`
}

// UrlResponse carries one URL.
type UrlResponse struct { //nolint:staticcheck // the contract names this schema UrlResponse
	URL string `json:"url"`
}

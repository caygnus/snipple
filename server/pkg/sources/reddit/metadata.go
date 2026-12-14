package reddit

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/httpmeta"
	"github.com/omkar273/snipple/server/pkg/sources/ytdlp"
)

const (
	userAgent  = "snipple/1"
	postPrefix = "t3_"
	kindPost   = "t3"
	kindReply  = "t1"
	removed    = "[removed]"
	deleted    = "[deleted]"
)

//nolint:gochecknoglobals // tests point these at httptest and set the pace to zero
var (
	baseURL  = "https://www.reddit.com"
	pace     = time.Second
	idFormat = regexp.MustCompile(`^[a-z0-9]{1,20}$`)
)

type galleryItem struct {
	MediaID string `json:"media_id"`
	Caption string `json:"caption"`
}

type crosspost struct {
	Permalink string `json:"permalink"`
	Title     string `json:"title"`
	Selftext  string `json:"selftext"`
	Author    string `json:"author"`
	Subreddit string `json:"subreddit"`
}

type thingData struct {
	LinkID              string          `json:"link_id"`
	Title               string          `json:"title"`
	Selftext            string          `json:"selftext"`
	Body                string          `json:"body"`
	Author              string          `json:"author"`
	AuthorFullname      string          `json:"author_fullname"`
	Subreddit           string          `json:"subreddit"`
	Permalink           string          `json:"permalink"`
	URLOverriddenByDest string          `json:"url_overridden_by_dest"`
	CreatedUTC          float64         `json:"created_utc"` //nolint:forbidigo // Reddit sends epoch seconds as a float
	Edited              json.RawMessage `json:"edited"`
	Over18              bool            `json:"over_18"`
	IsSelf              bool            `json:"is_self"`
	IsVideo             bool            `json:"is_video"`
	IsGallery           bool            `json:"is_gallery"`
	Media               struct {
		RedditVideo struct {
			Duration float64 `json:"duration"` //nolint:forbidigo // seconds
		} `json:"reddit_video"`
	} `json:"media"`
	GalleryData struct {
		Items []galleryItem `json:"items"`
	} `json:"gallery_data"`
	MediaMetadata map[string]struct {
		S struct {
			U string `json:"u"`
		} `json:"s"`
	} `json:"media_metadata"`
	CrosspostParentList []crosspost `json:"crosspost_parent_list"`
}

type thing struct {
	Kind string    `json:"kind"`
	Data thingData `json:"data"`
}

type listing struct {
	Data struct {
		Children []thing `json:"children"`
	} `json:"data"`
}

func (Adapter) Lookup(ctx context.Context, hc *http.Client, posts []sources.SavedPost) ([]sources.SavedPost, error) {
	hc = httpmeta.SameHost(hc)

	var out []sources.SavedPost

	for i := range posts {
		t, ok := endpointFor(posts[i].URL)
		if !ok {
			continue
		}

		if len(out) > 0 || i > 0 {
			if err := httpmeta.Pause(ctx, pace); err != nil {
				return nil, fmt.Errorf("reddit lookup: %w", err)
			}
		}

		e, found, err := lookupOne(ctx, hc, posts[i], t)
		if err != nil {
			return nil, err
		}

		if found {
			out = append(out, e)
		}
	}

	return out, nil
}

func lookupOne(ctx context.Context, hc *http.Client, p sources.SavedPost, t target) (sources.SavedPost, bool, error) {
	resp, err := httpmeta.Get(ctx, hc, t.url, http.Header{"User-Agent": {userAgent}})
	if err != nil {
		return p, false, fmt.Errorf("reddit lookup: %w", err)
	}

	switch {
	case resp.Status == http.StatusOK:
	case resp.Status == http.StatusForbidden:
		return p, false, sources.ErrNoMetadata
	case resp.Status == http.StatusTooManyRequests, resp.Status >= http.StatusInternalServerError:
		return p, false, fmt.Errorf("reddit lookup: %w", httpmeta.StatusError(resp.Status))
	default:
		return p, false, nil
	}

	var pages []listing
	if err := json.Unmarshal(resp.Body, &pages); err != nil {
		return p, false, fmt.Errorf("reddit lookup: %w", err)
	}

	e, found := enrich(p, pages, t.comment)

	return e, found, nil
}

type target struct {
	url     string
	comment bool
}

func endpointFor(rawURL string) (target, bool) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return target{}, false
	}

	seg := strings.Split(strings.Trim(u.Path, "/"), "/")

	var post, comment string

	if i := slices.Index(seg, "comments"); i >= 0 && len(seg) > i+1 {
		post = seg[i+1]
		if len(seg) > i+3 {
			comment = seg[i+3]
		}
	} else if id, _, _, err := (Adapter{}).Canonical(u); err == nil {
		post = strings.TrimPrefix(id, postPrefix)
	}

	if !idFormat.MatchString(post) || comment != "" && !idFormat.MatchString(comment) {
		return target{}, false
	}

	if comment != "" {
		return target{url: baseURL + "/comments/" + post + "/_/" + comment + ".json", comment: true}, true
	}

	return target{url: baseURL + "/comments/" + post + ".json"}, true
}

func enrich(p sources.SavedPost, pages []listing, isComment bool) (sources.SavedPost, bool) {
	post, ok := firstThing(pages, 0, kindPost)
	if !ok {
		return p, false
	}

	d := post.Data
	p.Community = d.Subreddit
	p.Author = ytdlp.Author(ytdlp.ID(d.AuthorFullname), "", authorName(d.Author), "")

	if reply, ok := firstThing(pages, 1, kindReply); isComment && ok {
		c := reply.Data
		p.Kind, p.Text = sources.KindComment, text(c.Body)
		p.Author = ytdlp.Author(ytdlp.ID(c.AuthorFullname), "", authorName(c.Author), "")
		p.PublishedAt = epoch(c.CreatedUTC)
		p.Sensitive = d.Over18
		p.InReplyTo = &sources.PostRef{
			URL:        baseURL + d.Permalink,
			ExternalID: c.LinkID,
			Title:      text(d.Title),
			Author:     ytdlp.Author("", "", authorName(d.Author), ""),
		}

		return p, true
	}

	p.Kind, p.Title, p.Text = sources.KindPost, text(d.Title), text(d.Selftext)
	p.PublishedAt = epoch(d.CreatedUTC)
	p.Sensitive = d.Over18

	var edited float64 //nolint:forbidigo // Reddit sends epoch seconds as a float

	if json.Unmarshal(d.Edited, &edited) == nil {
		p.EditedAt = epoch(edited)
	}

	switch {
	case !d.IsSelf && d.URLOverriddenByDest != "":
		p.Card = &sources.LinkCard{URL: d.URLOverriddenByDest, Title: text(d.Title)}
	case d.IsVideo:
		p.Media = []sources.MediaHint{{Kind: "video", URL: p.URL, Duration: d.Media.RedditVideo.Duration}}
	case d.IsGallery:
		p.Media = gallery(d)
	}

	if len(d.CrosspostParentList) > 0 {
		x := d.CrosspostParentList[0]
		p.Quote = &sources.PostRef{
			URL:       baseURL + x.Permalink,
			Title:     text(x.Title),
			Text:      text(x.Selftext),
			Author:    ytdlp.Author("", "", authorName(x.Author), ""),
			Community: x.Subreddit,
		}
	}

	return p, true
}

func gallery(d thingData) []sources.MediaHint {
	return lo.FilterMap(d.GalleryData.Items, func(it galleryItem, _ int) (sources.MediaHint, bool) {
		u := html.UnescapeString(d.MediaMetadata[it.MediaID].S.U)

		return sources.MediaHint{Kind: "image", URL: u, Alt: text(it.Caption)}, u != ""
	})
}

func firstThing(pages []listing, i int, kind string) (thing, bool) {
	if i >= len(pages) || len(pages[i].Data.Children) == 0 || pages[i].Data.Children[0].Kind != kind {
		return thing{}, false
	}

	return pages[i].Data.Children[0], true
}

func epoch(sec float64) *time.Time { //nolint:forbidigo // Reddit sends epoch seconds as a float
	if sec <= 0 {
		return nil
	}

	t := time.Unix(int64(sec), 0).UTC()

	return &t
}

func text(s string) string {
	if s == removed || s == deleted {
		return ""
	}

	return html.UnescapeString(s)
}

func authorName(a string) string {
	if a == deleted {
		return ""
	}

	return a
}

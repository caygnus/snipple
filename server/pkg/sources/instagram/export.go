package instagram

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/pkg/sources"
)

var (
	_ sources.ExportParser = Adapter{}

	hashtag = regexp.MustCompile(`#([\p{L}\p{M}\p{N}_]+)`)
)

type cell struct {
	Href      string `json:"href"`
	Value     string `json:"value"`
	Timestamp int64  `json:"timestamp"`
}

type oldItem struct {
	Title string          `json:"title"`
	Data  map[string]cell `json:"string_map_data"`
}

type label struct {
	Label          string       `json:"label"`
	Title          string       `json:"title"`
	Value          string       `json:"value"`
	Href           string       `json:"href"`
	TimestampValue int64        `json:"timestamp_value"`
	Dict           []labelGroup `json:"dict"`
}

type labelGroup struct {
	Dict []label `json:"dict"`
}

type newItem struct {
	Timestamp int64   `json:"timestamp"`
	Labels    []label `json:"label_values"`
}

type exportFile struct {
	Posts       []oldItem `json:"saved_saved_media"`
	Collections []oldItem `json:"saved_saved_collections"`
	newItem
}

func (Adapter) Detect(name string, head []byte) bool {
	return sources.MatchBase(name, "saved_posts.json", "saved_collections.json", "saved_*.html") ||
		bytes.Contains(head, []byte("saved_saved_media")) ||
		(bytes.Contains(head, []byte("label_values")) && bytes.Contains(head, []byte("instagram.com")))
}

func (Adapter) Parse(ctx context.Context, files fs.FS, emit func(sources.SavedPost) error) error {
	var posts, members []sources.SavedPost

	err := sources.ReadFiles(ctx, files, func(name string) bool {
		return sources.MatchBase(name, "saved_posts.json", "saved_collections.json")
	}, func(name string, data []byte) error {
		file, items := decode(data)
		if sources.MatchBase(name, "saved_posts.json") {
			posts = append(posts, oldPosts(file.Posts)...)
			posts = append(posts, lo.FilterMap(items, newPost)...)
		} else {
			members = append(members, oldMembers(file.Collections)...)
			members = append(members, collectionMembers(items)...)
		}

		return nil
	})
	if err != nil {
		return err
	}

	merged := newMerger()
	all := slices.Concat(posts, members)

	for i := range all {
		merged.add(all[i])
	}

	if len(merged.order) == 0 {
		if err := scanForURLs(ctx, files, merged); err != nil {
			return err
		}
	}

	for _, k := range merged.order {
		if err := emit(*merged.posts[k]); err != nil {
			return err
		}
	}

	return nil
}

func decode(data []byte) (exportFile, []newItem) {
	var file exportFile

	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("[")) {
		var items []newItem
		_ = json.Unmarshal(data, &items)

		return file, items
	}

	_ = json.Unmarshal(data, &file)
	if len(file.Labels) == 0 {
		return file, nil
	}

	return file, []newItem{file.newItem}
}

func oldPosts(items []oldItem) []sources.SavedPost {
	return lo.FilterMap(items, func(it oldItem, _ int) (sources.SavedPost, bool) {
		c, ok := hrefCell(it)
		if !ok {
			return sources.SavedPost{}, false
		}

		p := basePost(c.Href)
		p.SavedAt = sources.UnixTime(timestampOf(it, c))
		p.Author = author(it.Title)

		return p, true
	})
}

func oldMembers(items []oldItem) []sources.SavedPost {
	var out []sources.SavedPost

	name := ""

	for _, it := range items {
		c, ok := hrefCell(it)
		if !ok {
			name = headerName(it)

			continue
		}

		p := basePost(c.Href)
		p.SavedAt = sources.UnixTime(timestampOf(it, c))
		p.Author = author(c.Value)
		p.Collections = collections(name)
		out = append(out, p)
	}

	return out
}

func hrefCell(it oldItem) (cell, bool) {
	for _, k := range slices.Sorted(maps.Keys(it.Data)) {
		if c := it.Data[k]; c.Href != "" {
			return c, true
		}
	}

	return cell{}, false
}

func timestampOf(it oldItem, href cell) int64 {
	if href.Timestamp > 0 {
		return href.Timestamp
	}

	for _, k := range slices.Sorted(maps.Keys(it.Data)) {
		if ts := it.Data[k].Timestamp; ts > 0 {
			return ts
		}
	}

	return 0
}

func headerName(it oldItem) string {
	if c, ok := it.Data["Name"]; ok {
		return fixMojibake(c.Value)
	}

	for _, k := range slices.Sorted(maps.Keys(it.Data)) {
		if v := it.Data[k].Value; v != "" {
			return fixMojibake(v)
		}
	}

	return ""
}

func newPost(it newItem, _ int) (sources.SavedPost, bool) {
	p, ok := fromLabels(it.Labels)
	p.SavedAt = sources.UnixTime(it.Timestamp)

	return p, ok
}

func collectionMembers(items []newItem) []sources.SavedPost {
	var out []sources.SavedPost

	for _, it := range items {
		name := fixMojibake(labelValue(it.Labels, "Name"))

		updated, _ := lo.Find(it.Labels, func(l label) bool { return l.TimestampValue > 0 })
		savedAt := sources.UnixTime(lo.Ternary(it.Timestamp > 0, it.Timestamp, updated.TimestampValue))

		for _, l := range it.Labels {
			if l.Title != "Media" {
				continue
			}

			for _, g := range l.Dict {
				if p, ok := fromLabels(g.Dict); ok {
					p.SavedAt = savedAt
					p.Collections = collections(name)
					out = append(out, p)
				}
			}
		}
	}

	return out
}

func fromLabels(labels []label) (sources.SavedPost, bool) {
	l, ok := lo.Find(labels, func(l label) bool { return l.Label == "URL" })
	raw := lo.Ternary(l.Value != "", l.Value, l.Href)

	if !ok || raw == "" {
		return sources.SavedPost{}, false
	}

	p := basePost(raw)
	p.Text = fixMojibake(labelValue(labels, "Caption"))
	p.Tags = hashtags(p.Text)

	for _, owner := range labels {
		if owner.Title == "Owner" {
			for _, g := range owner.Dict {
				p.Author = author(labelValue(g.Dict, "Username"))
			}
		}
	}

	return p, true
}

func labelValue(labels []label, name string) string {
	l, _ := lo.Find(labels, func(l label) bool { return l.Label == name })

	return l.Value
}

func basePost(raw string) sources.SavedPost {
	return sources.SavedPost{URL: raw, Platform: "instagram", Kind: kindOf(raw)}
}

func kindOf(raw string) sources.Kind {
	if u, err := url.Parse(raw); err == nil {
		seg, _, _ := strings.Cut(strings.TrimPrefix(u.Path, "/"), "/")
		if slices.Contains([]string{"reel", "reels", "tv"}, seg) {
			return sources.KindVideo
		}
	}

	return sources.KindPost
}

func author(handle string) *sources.Author {
	if handle = fixMojibake(handle); handle == "" {
		return nil
	}

	return &sources.Author{Handle: handle}
}

func collections(name string) []string {
	if name == "" {
		return nil
	}

	return []string{name}
}

func hashtags(text string) []string {
	return lo.Uniq(lo.Map(hashtag.FindAllStringSubmatch(text, -1), func(m []string, _ int) string { return m[1] }))
}

type merger struct {
	order []string
	posts map[string]*sources.SavedPost
}

func newMerger() *merger { return &merger{posts: map[string]*sources.SavedPost{}} }

func (m *merger) add(p sources.SavedPost) {
	key := canonicalKey(p.URL)

	have, ok := m.posts[key]
	if !ok {
		m.order = append(m.order, key)
		m.posts[key] = &p

		return
	}

	have.SavedAt = lo.CoalesceOrEmpty(have.SavedAt, p.SavedAt)
	have.Author = lo.CoalesceOrEmpty(have.Author, p.Author)
	have.Text = lo.CoalesceOrEmpty(have.Text, p.Text)
	have.Tags = lo.CoalesceSliceOrEmpty(have.Tags, p.Tags)
	have.Collections = lo.Uniq(slices.Concat(have.Collections, p.Collections))
}

func canonicalKey(raw string) string {
	if u, err := url.Parse(raw); err == nil {
		if _, canonical, _, err := (Adapter{}).Canonical(u); err == nil {
			return canonical
		}
	}

	return raw
}

func scanForURLs(ctx context.Context, files fs.FS, m *merger) error {
	return sources.ReadFiles(ctx, files, func(string) bool { return true }, func(_ string, data []byte) error {
		text := string(bytes.ReplaceAll(data, []byte(`\/`), []byte("/")))

		for _, token := range strings.FieldsFunc(text, isURLBreak) {
			if p, ok := postFromToken(token); ok {
				m.add(p)
			}
		}

		return nil
	})
}

func isURLBreak(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(`"'<>()\,;=`, r) }

func postFromToken(token string) (sources.SavedPost, bool) {
	u, err := url.Parse(token)
	if err != nil || u.Scheme != "https" || !(Adapter{}).Match(u) {
		return sources.SavedPost{}, false
	}

	if id, _, _, err := (Adapter{}).Canonical(u); err != nil || id == "" {
		return sources.SavedPost{}, false
	}

	return basePost("https://" + u.Host + u.Path), true
}

func fixMojibake(s string) string {
	b := make([]byte, 0, len(s))

	for _, r := range s {
		if r > 0xFF {
			return s
		}

		b = append(b, byte(r&0xFF))
	}

	if fixed := string(b); fixed != s && utf8.Valid(b) {
		return fixed
	}

	return s
}

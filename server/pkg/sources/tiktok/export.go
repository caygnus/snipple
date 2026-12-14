package tiktok

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"strings"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/pkg/sources"
)

const dateLayout = "2006-01-02 15:04:05"

var _ sources.ExportParser = Adapter{}

func (Adapter) Detect(name string, head []byte) bool {
	return isJSON(name) || isText(name) || bytes.Contains(head, []byte("FavoriteVideoList"))
}

func (Adapter) Parse(ctx context.Context, files fs.FS, emit func(sources.SavedPost) error) error {
	return sources.ReadFiles(ctx, files, func(name string) bool { return isJSON(name) || isText(name) },
		func(name string, data []byte) error {
			posts := textFavorites(data)
			if isJSON(name) {
				posts = jsonFavorites(data)
			}

			for i := range posts {
				if err := emit(posts[i]); err != nil {
					return err
				}
			}

			return nil
		})
}

func isJSON(name string) bool { return sources.MatchBase(name, "user_data*.json") }

func isText(name string) bool { return sources.MatchBase(name, "*favorite*.txt") }

func video(link, date string) sources.SavedPost {
	return sources.SavedPost{URL: link, Platform: "tiktok", Kind: sources.KindVideo, SavedAt: sources.ParseTime(date, dateLayout)}
}

func jsonFavorites(data []byte) []sources.SavedPost {
	var doc map[string]json.RawMessage
	if json.Unmarshal(data, &doc) != nil {
		return nil
	}

	for _, root := range []string{"Likes and Favorites", "Activity", "Your Activity"} {
		var sections map[string]json.RawMessage

		var favorites struct {
			List []map[string]string `json:"FavoriteVideoList"`
		}

		if json.Unmarshal(doc[root], &sections) != nil || json.Unmarshal(sections["Favorite Videos"], &favorites) != nil {
			continue
		}

		return lo.FilterMap(favorites.List, func(item map[string]string, _ int) (sources.SavedPost, bool) {
			link := fieldFold(item, "link")

			return video(link, fieldFold(item, "date")), link != ""
		})
	}

	return nil
}

func fieldFold(item map[string]string, key string) string {
	for k, v := range item {
		if strings.EqualFold(k, key) {
			return strings.TrimSpace(v)
		}
	}

	return ""
}

func textFavorites(data []byte) []sources.SavedPost {
	var out []sources.SavedPost

	date := ""
	sc := bufio.NewScanner(bytes.NewReader(data))

	for sc.Scan() {
		key, value, _ := strings.Cut(sc.Text(), ":")
		value = strings.TrimSpace(value)

		switch strings.ToLower(strings.TrimSpace(key)) {
		case "date":
			date = value
		case "link":
			if value != "" {
				out = append(out, video(value, date))
			}

			date = ""
		}
	}

	return out
}

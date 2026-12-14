package youtube

import (
	"bytes"
	"context"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/omkar273/snipple/server/pkg/sources"
)

var (
	_ sources.ExportParser = Adapter{}

	videoID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
)

const likedPlaylist = "Liked videos"

func (Adapter) Detect(name string, head []byte) bool {
	if sources.MatchBase(name, "*.csv") && strings.Contains(strings.ToLower(name), "playlists/") {
		return true
	}

	return bytes.Contains(bytes.ToLower(head), []byte("video id"))
}

func (Adapter) Parse(ctx context.Context, files fs.FS, emit func(sources.SavedPost) error) error {
	return sources.ReadFiles(ctx, files, func(name string) bool {
		return sources.MatchBase(name, "*.csv") && !sources.MatchBase(name, "playlists.csv")
	}, func(name string, data []byte) error {
		playlist := strings.TrimSuffix(strings.TrimSuffix(path.Base(name), ".csv"), "-videos")
		if strings.EqualFold(playlist, likedPlaylist) {
			return nil
		}

		rows, err := sources.ReadCSV(data)
		if err != nil {
			return nil //nolint:nilerr // a CSV that does not parse is not a playlist
		}

		return emitRows(rows, playlist, emit)
	})
}

func emitRows(rows [][]string, playlist string, emit func(sources.SavedPost) error) error {
	inData := false

	for _, row := range rows {
		if !inData {
			inData = strings.EqualFold(strings.TrimSpace(row[0]), "video id")

			continue
		}

		id := strings.TrimSpace(row[0])
		if !videoID.MatchString(id) {
			continue
		}

		p := sources.SavedPost{
			URL:         "https://www.youtube.com/watch?v=" + id,
			Platform:    "youtube",
			ExternalID:  id,
			Kind:        sources.KindVideo,
			Collections: []string{playlist},
		}
		if len(row) > 1 {
			p.SavedAt = sources.ParseTime(row[1], time.RFC3339)
		}

		if err := emit(p); err != nil {
			return err
		}
	}

	return nil
}

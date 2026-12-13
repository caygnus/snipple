package x

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/ytdlp"
)

const extraRepostedBy = "reposted_by"

type repostedBy struct {
	Handle string `json:"handle"`
}

func (Adapter) MapFetch(base sources.SavedPost, raw []json.RawMessage) (sources.SavedPost, error) {
	if len(raw) == 0 {
		return base, nil
	}

	entries, err := ytdlp.Decode(raw)
	if err != nil {
		return base, err
	}

	first := entries[0]
	post := ytdlp.Common(base, entries)
	post.Kind = sources.KindPost
	post.Tags = ytdlp.CapTags(first.Tags)
	post.Sensitive = first.Sensitive()
	post.Author = ytdlp.Author(first.ChannelID, first.Uploader, string(first.UploaderID), first.UploaderURL)

	if base.ExternalID != "" && first.DisplayID != "" && base.ExternalID != string(first.DisplayID) {
		if handle := pathHandle(base.URL); handle != "" {
			ytdlp.SetExtra(&post, extraRepostedBy, repostedBy{Handle: handle})
		}
	}

	return post, nil
}

func pathHandle(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}

	seg, _, _ := strings.Cut(strings.TrimPrefix(u.Path, "/"), "/")
	if seg == "i" {
		return ""
	}

	return seg
}

package fetch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/samber/lo"
)

const (
	maxEntries      = 20
	metadataTimeout = 45 * time.Second
	mediaTimeout    = 170 * time.Second
	mediaFormats    = "ba[abr<=96]/ba/b[height<=480]/w,bv*[height<=480]/wv*/b[height<=480]/w"
	downloadPrefix  = "dl."

	kindVideo = "video"
	kindImage = "image"
	kindText  = "text"
	kindPage  = "page"
)

var errNoDownload = errors.New("fetch: yt-dlp downloaded nothing")

func YtDlpArgs(t Target, want Want, itemDir, proxy, rawURL string) []string {
	args := []string{
		"--ignore-config", "--no-cache-dir", "--no-playlist",
		"--use-extractors", strings.Join(t.Extractors, ","),
		"--proxy", proxy,
		"--socket-timeout", "20",
		"--retries", "1", "--extractor-retries", "1",
		"--no-warnings", "--ignore-no-formats-error", "--dump-json",
	}

	if want == WantMedia {
		args = append(args,
			"--no-simulate", "--downloader", "native", "--max-filesize", "100M",
			"--match-filters", "!is_live", "--no-part", "--no-mtime", "--restrict-filenames",
			"-f", mediaFormats,
			"-o", filepath.Join(itemDir, downloadPrefix+"%(format_id)s.%(ext)s"),
		)
	} else {
		args = append(args, "--skip-download")
	}

	return append(args, "--", rawURL)
}

func (s *Server) fetchMedia(ctx context.Context, req FetchRequest, t Target, resp *FetchResponse) {
	if len(t.Extractors) == 0 {
		resp.Error = ErrUnsupported

		return
	}

	dir := filepath.Clean(s.itemDir(req.ItemID))
	if !strings.HasPrefix(dir, filepath.Join(s.cfg.MediaDir, "items")+string(filepath.Separator)) {
		resp.Error = ErrFetchFailed

		return
	}

	if req.Want == WantMedia {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			resp.Error = ErrFetchFailed

			return
		}

		defer removeDownloads(dir)
	}

	timeout := lo.Ternary(req.Want == WantMedia, mediaTimeout, metadataTimeout)
	stdout, stderr, err := runTool(ctx, s.cfg.Tools.Run, timeout, s.cfg.Tools.YtDlp, YtDlpArgs(t, req.Want, dir, s.cfg.ProxyURL, req.URL)...)
	info := parseEntries(stdout)
	resp.Entries, resp.Kind, resp.DurationSeconds = info.entries, info.kind, info.seconds

	switch {
	case keptAfterTimeout(req.Want, err, info):
		resp.Error = ErrTooLarge
	case err != nil:
		resp.Blocked, resp.BlockReason, resp.Error = classify(err, string(stderr), t)
	case info.kind != kindVideo:
		s.addPage(ctx, resp)
	case req.Want == WantMedia:
		s.addMedia(ctx, dir, string(stderr), t, resp)
	}
}

func keptAfterTimeout(want Want, err error, info ytInfo) bool {
	return want == WantMedia && errors.Is(err, context.DeadlineExceeded) && len(info.entries) > 0
}

func (s *Server) addMedia(ctx context.Context, dir, stderr string, t Target, resp *FetchResponse) {
	audio, frames, err := processDownloads(ctx, s.cfg.Tools, dir)

	switch {
	case errors.Is(err, errNoDownload):
		resp.Blocked, resp.BlockReason, resp.Error = classify(err, stderr, t)
	case err != nil:
		resp.Error = errorCode(err)
	default:
		resp.AudioFile = lo.Ternary(audio == "", "", s.rel(audio))
		resp.FrameFiles = lo.Map(frames, func(f string, _ int) string { return s.rel(f) })
	}
}

func removeDownloads(dir string) {
	files, _ := filepath.Glob(filepath.Join(dir, downloadPrefix+"*"))
	for _, f := range files {
		_ = os.Remove(f)
	}
}

type ytInfo struct {
	entries              []json.RawMessage
	kind                 string
	seconds              int
	hasFormats, hasThumb bool
}

func parseEntries(stdout []byte) ytInfo {
	var info ytInfo

	for line := range bytes.Lines(stdout) {
		if len(info.entries) == maxEntries {
			break
		}

		var e map[string]json.RawMessage
		if json.Unmarshal(line, &e) == nil && e != nil {
			info.add(e)
		}
	}

	switch {
	case info.hasFormats:
		info.kind = kindVideo
	case info.hasThumb:
		info.kind = kindImage
	default:
		info.kind = kindText
	}

	return info
}

func (info *ytInfo) add(e map[string]json.RawMessage) {
	if !info.hasFormats && nonEmptyArray(e["formats"]) {
		info.hasFormats, info.seconds = true, ceilSeconds(e["duration"])
	}

	info.hasThumb = info.hasThumb || nonEmptyArray(e["thumbnails"]) || nonEmptyString(e["thumbnail"])

	if b, err := json.Marshal(trimEntry(e)); err == nil {
		info.entries = append(info.entries, b)
	}
}

func trimEntry(e map[string]json.RawMessage) map[string]json.RawMessage {
	for _, k := range []string{"formats", "requested_formats", "requested_downloads", "thumbnails", "heatmap", "http_headers"} {
		delete(e, k)
	}

	if raw, ok := e["automatic_captions"]; ok {
		e["automatic_captions"] = vttTracks(raw, func(lang string) bool { return strings.HasSuffix(lang, "-orig") })
	}

	if raw, ok := e["subtitles"]; ok {
		e["subtitles"] = vttTracks(raw, func(string) bool { return true })
	}

	return e
}

func vttTracks(raw json.RawMessage, keep func(lang string) bool) json.RawMessage {
	var langs map[string][]json.RawMessage
	if json.Unmarshal(raw, &langs) != nil || langs == nil {
		return raw
	}

	kept := lo.PickBy(langs, func(lang string, _ []json.RawMessage) bool { return keep(lang) })
	vtt := lo.MapValues(kept, func(tracks []json.RawMessage, _ string) []json.RawMessage {
		return lo.Filter(tracks, func(t json.RawMessage, _ int) bool {
			var f struct {
				Ext string `json:"ext"`
			}

			return json.Unmarshal(t, &f) == nil && f.Ext == "vtt"
		})
	})

	b, err := json.Marshal(vtt)
	if err != nil {
		return raw
	}

	return b
}

func nonEmptyArray(raw json.RawMessage) bool {
	var a []json.RawMessage

	return json.Unmarshal(raw, &a) == nil && len(a) > 0
}

func nonEmptyString(raw json.RawMessage) bool {
	var s string

	return json.Unmarshal(raw, &s) == nil && s != ""
}

func ceilSeconds(raw json.RawMessage) int {
	return int(math.Ceil(durationOf(raw))) //nolint:forbidigo // a duration in seconds, not an exact value
}

func durationOf(raw json.RawMessage) float64 { //nolint:forbidigo // a duration in seconds, not an exact value
	var n json.Number
	if json.Unmarshal(raw, &n) != nil {
		return 0
	}

	d, err := n.Float64()
	if err != nil {
		return 0
	}

	return d
}

func classify(exit error, stderr string, t Target) (blocked bool, reason BlockReason, code ErrorCode) { //nolint:nonamedreturns // the results are documented by name
	if t.Blocked != nil && t.Blocked(stderr) {
		return true, BlockPlatform, ""
	}

	low := strings.ToLower(stderr)
	has := func(subs ...string) bool {
		return lo.SomeBy(subs, func(s string) bool { return strings.Contains(low, strings.ToLower(s)) })
	}

	switch {
	case has("HTTP Error 429"):
		return true, BlockRateLimited, ""
	case has("Private video", "This video is private", "login required", "This account is private"):
		return false, "", ErrPrivate
	case has("Video unavailable", "has been removed", "HTTP Error 404", "does not exist", "content isn't available"):
		return false, "", ErrGone
	case has("Unsupported URL", "No suitable extractor"):
		return false, "", ErrUnsupported
	case has("larger than max-filesize"):
		return false, "", ErrTooLarge
	case errors.Is(exit, context.DeadlineExceeded):
		return false, "", ErrTimeout
	default:
		return false, "", ErrFetchFailed
	}
}

func ExecRun(ctx context.Context, name string, args ...string) (stdout, stderr []byte, err error) { //nolint:nonamedreturns // the results are documented by name
	var out, errb bytes.Buffer

	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // the caller chooses the tool; Config.Tools holds fixed paths
	cmd.Stdout = &out
	cmd.Stderr = &errb
	cmd.WaitDelay = time.Second

	err = cmd.Run()
	if ctx.Err() != nil {
		err = ctx.Err()
	}

	return out.Bytes(), errb.Bytes(), err
}

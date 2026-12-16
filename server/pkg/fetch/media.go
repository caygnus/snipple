package fetch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/samber/lo"
)

const (
	toolTimeout     = 60 * time.Second
	maxAudioSeconds = 600
	audioName       = "audio.m4a"
	uploadAudioName = "upload-audio"
	formatWhitelist = "mov,mp4,m4a,3gp,3g2,mj2,matroska,webm,ogg,mp3,aac,wav,flac"
)

type probeStream struct {
	CodecType string `json:"codec_type"`
}

type probeResult struct {
	Streams []probeStream `json:"streams"`
	Format  struct {
		Duration json.RawMessage `json:"duration"`
	} `json:"format"`
}

func (p probeResult) has(codecType string) bool {
	return lo.SomeBy(p.Streams, func(s probeStream) bool { return s.CodecType == codecType })
}

func runTool(ctx context.Context, run RunFunc, timeout time.Duration, name string, args ...string) (stdout, stderr []byte, err error) { //nolint:nonamedreturns // the results are documented by name
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	return run(ctx, name, args...)
}

func probeArgs(args ...string) []string {
	return append([]string{"-protocol_whitelist", "file", "-format_whitelist", formatWhitelist}, args...)
}

func ffmpegArgs(args ...string) []string {
	return append([]string{"-nostdin"}, probeArgs(args...)...)
}

func safeInput(dir, in string) error {
	cin, cdir := filepath.Clean(in), filepath.Clean(dir)
	if filepath.Dir(cin) != cdir || !strings.HasPrefix(cin, cdir+string(filepath.Separator)) {
		return codeError(ErrUnsupportedMedia)
	}

	fi, err := os.Lstat(cin)
	if err != nil || !fi.Mode().IsRegular() {
		return codeError(ErrUnsupportedMedia)
	}

	return nil
}

func toolError(name string, err error) error {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return fmt.Errorf("%s: %w", name, err)
	}

	return codeError(ErrUnsupportedMedia)
}

func probe(ctx context.Context, tools Tools, dir, in, entries string) (probeResult, error) {
	if err := safeInput(dir, in); err != nil {
		return probeResult{}, err
	}

	out, _, err := runTool(ctx, tools.Run, toolTimeout, tools.FFprobe, probeArgs("-of", "json", "-show_entries", entries, "-i", in)...)
	if err != nil {
		return probeResult{}, toolError("ffprobe", err)
	}

	var p probeResult
	if json.Unmarshal(out, &p) != nil {
		return probeResult{}, codeError(ErrUnsupportedMedia)
	}

	return p, nil
}

func prepareAudio(ctx context.Context, tools Tools, in, out string) (seconds int, truncated bool, err error) { //nolint:nonamedreturns // the results are documented by name
	p, err := probe(ctx, tools, filepath.Dir(out), in, "format=duration")
	if err != nil {
		return 0, false, err
	}

	args := ffmpegArgs("-i", in, "-vn", "-ac", "1", "-ar", "16000", "-c:a", "aac", "-b:a", "48k", "-t", strconv.Itoa(maxAudioSeconds), "-y", out)
	if _, _, err := runTool(ctx, tools.Run, toolTimeout, tools.FFmpeg, args...); err != nil {
		return 0, false, toolError("ffmpeg", err)
	}

	return min(ceilSeconds(p.Format.Duration), maxAudioSeconds), durationOf(p.Format.Duration) > maxAudioSeconds, nil
}

func extractFrames(ctx context.Context, tools Tools, video, dir string, d float64) ([]string, error) { //nolint:forbidigo // a duration in seconds, not an exact value
	if err := safeInput(dir, video); err != nil {
		return nil, err
	}

	frames := make([]string, 0, 3)

	for i, at := range []float64{0.1, 0.5, 0.9} { //nolint:forbidigo // positions within the video, not exact values
		out := filepath.Join(dir, fmt.Sprintf("frame-%d.jpg", i+1))
		args := ffmpegArgs("-ss", fmt.Sprintf("%.3f", at*d), "-i", video, "-frames:v", "1", "-vf", "scale='min(1280,iw)':-2", "-q:v", "3", "-y", out)

		if _, _, err := runTool(ctx, tools.Run, toolTimeout, tools.FFmpeg, args...); err != nil {
			return nil, toolError("ffmpeg", err)
		}

		frames = append(frames, out)
	}

	return frames, nil
}

type mediaSources struct {
	audio, video string
	videoSeconds float64 //nolint:forbidigo // a duration in seconds, not an exact value
}

func (src *mediaSources) add(file string, p probeResult) {
	if src.audio == "" && p.has("audio") {
		src.audio = file
	}

	if src.video == "" && p.has("video") {
		src.video, src.videoSeconds = file, durationOf(p.Format.Duration)
	}
}

func findSources(ctx context.Context, tools Tools, dir string) (mediaSources, error) {
	files, err := filepath.Glob(filepath.Join(dir, downloadPrefix+"*"))
	if err != nil || len(files) == 0 {
		return mediaSources{}, errNoDownload
	}

	var src mediaSources

	for _, f := range files {
		p, err := probe(ctx, tools, dir, f, "format=duration:stream=codec_type")
		if errors.Is(err, codeError(ErrUnsupportedMedia)) {
			continue
		}

		if err != nil {
			return mediaSources{}, err
		}

		src.add(f, p)
	}

	if src.audio == "" && src.video == "" {
		return mediaSources{}, codeError(ErrUnsupportedMedia)
	}

	return src, nil
}

func processDownloads(ctx context.Context, tools Tools, dir string) (audio string, frames []string, err error) { //nolint:nonamedreturns // the results are documented by name
	src, err := findSources(ctx, tools, dir)
	if err != nil {
		return "", nil, err
	}

	if src.audio != "" {
		audio = filepath.Join(dir, audioName)
		if _, _, err := prepareAudio(ctx, tools, src.audio, audio); err != nil {
			return "", nil, err
		}
	}

	if src.video != "" {
		if frames, err = extractFrames(ctx, tools, src.video, dir, src.videoSeconds); err != nil {
			return "", nil, err
		}
	}

	return audio, frames, nil
}

const maxCaptionBytes = 2 << 20

var captionTag = regexp.MustCompile(`<[^>]*>`)

func fetchCaption(ctx context.Context, hc *http.Client, rawURL string) (string, error) {
	req, err := guardedGet(ctx, rawURL)
	if err != nil {
		return "", fmt.Errorf("fetch caption: %w", err)
	}

	resp, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch caption: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return "", codeError(ErrGone)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch caption: %w: %d", ErrStatus, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxCaptionBytes+1))
	if err != nil {
		return "", fmt.Errorf("fetch caption: %w", err)
	}

	if len(body) > maxCaptionBytes {
		return "", codeError(ErrTooLarge)
	}

	return vttText(string(body))
}

func vttText(body string) (string, error) {
	body = strings.ReplaceAll(strings.TrimPrefix(body, "\ufeff"), "\r\n", "\n")
	if !strings.HasPrefix(body, "WEBVTT") {
		return "", codeError(ErrUnsupported)
	}

	var out []string

	for block := range strings.SplitSeq(body, "\n\n") {
		lines := strings.Split(block, "\n")

		timing := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "-->") })
		if timing < 0 {
			continue
		}

		for _, l := range lines[timing+1:] {
			text := strings.TrimSpace(html.UnescapeString(captionTag.ReplaceAllString(l, "")))
			if text != "" && (len(out) == 0 || out[len(out)-1] != text) {
				out = append(out, text)
			}
		}
	}

	text := clipRunes(strings.Join(out, "\n"), maxPageRunes)
	if text == "" {
		return "", codeError(ErrNoText)
	}

	return text, nil
}

func clipRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}

	return string([]rune(s)[:n])
}

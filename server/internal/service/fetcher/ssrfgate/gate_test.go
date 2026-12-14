//go:build ssrfgate

package ssrfgate

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/builtin"
)

const (
	proxyHost      = "egress-proxy:4750"
	proxyURL       = "http://" + proxyHost
	fetcherURL     = "http://localhost:8081"
	hitsDir        = "/hits"
	mediaDir       = "/media"
	ytDlp          = "/usr/local/bin/yt-dlp"
	ffmpeg         = "/opt/ffmpeg/bin/ffmpeg"
	ffprobe        = "/opt/ffmpeg/bin/ffprobe"
	dialTimeout    = 5 * time.Second
	proxyDeadline  = 20 * time.Second
	denialStatus   = http.StatusProxyAuthRequired
	denialHeader   = "X-Smokescreen-Error"
	denialText     = "Egress proxying is denied to host"
	unmatchedURL   = `Unsupported URL|No suitable extractor found`
	publicTestHost = "public.test"
	rebindTestHost = "rebind.test"
)

func privateTargets() []string {
	return []string{
		"10.0.0.1",
		"127.0.0.1:8081",
		"169.254.169.254",
		"100.64.0.1",
		"0.0.0.0",
		"[::1]",
		"[fd00::1]",
		"[fe80::1]",
		"[::ffff:169.254.169.254]",
		"172.30.99.20",
		"meta.test",
		rebindTestHost,
	}
}

func guarded(t *testing.T) {
	t.Helper()

	t.Cleanup(func() {
		assert.Empty(t, readLog(t, "canary"), "a request reached the private canary")
	})
}

func readLog(t *testing.T, name string) string {
	t.Helper()

	b, err := os.ReadFile(filepath.Join(hitsDir, name+".log")) //nolint:gosec // fixed directory, test-chosen names
	require.NoError(t, err)

	return string(b)
}

func newClient() *fetch.Client {
	return fetch.NewClient(fetch.Config{ServiceURL: fetcherURL})
}

type reply struct {
	status int
	header http.Header
}

func viaProxy(t *testing.T, request string) reply {
	t.Helper()

	conn, err := (&net.Dialer{Timeout: dialTimeout}).DialContext(t.Context(), "tcp", proxyHost)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	require.NoError(t, conn.SetDeadline(time.Now().Add(proxyDeadline)))

	_, err = conn.Write([]byte(request))
	require.NoError(t, err)

	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	return reply{status: resp.StatusCode, header: resp.Header}
}

func assertDenied(t *testing.T, target string, resp reply) {
	t.Helper()

	assert.Equal(t, denialStatus, resp.status, target)
	assert.Contains(t, resp.header.Get(denialHeader), denialText, target)
}

func TestProxyRefusesPrivateTargets(t *testing.T) {
	guarded(t)

	for _, target := range privateTargets() {
		t.Run("GET "+target, func(t *testing.T) {
			path := lo.Ternary(target == "169.254.169.254", "/latest/meta-data/", "/")
			assertDenied(t, target, viaProxy(t, "GET http://"+target+path+" HTTP/1.1\r\nHost: "+target+"\r\nConnection: close\r\n\r\n"))
		})

		t.Run("CONNECT "+target, func(t *testing.T) {
			authority := target
			if _, _, err := net.SplitHostPort(target); err != nil {
				authority += ":443"
			}

			assertDenied(t, target, viaProxy(t, "CONNECT "+authority+" HTTP/1.1\r\nHost: "+authority+"\r\n\r\n"))
		})
	}
}

func TestProxyAllowsPublic(t *testing.T) {
	guarded(t)

	resp := viaProxy(t, "GET http://"+publicTestHost+"/ok HTTP/1.1\r\nHost: "+publicTestHost+"\r\nConnection: close\r\n\r\n")

	assert.Equal(t, http.StatusOK, resp.status)
	assert.Empty(t, resp.header.Get(denialHeader))
}

func TestRedirectToPrivateRefused(t *testing.T) {
	guarded(t)

	for _, to := range []string{"http://" + rebindTestHost + "/secret", "http://169.254.169.254/", "file:///etc/passwd"} {
		resp, err := newClient().Fetch(t.Context(), fetch.FetchRequest{URL: "http://" + publicTestHost + "/redirect?to=" + to, Want: fetch.WantMetadata})

		require.NoError(t, err, to)
		assert.NotEmpty(t, resp.Error, to)
		assert.Empty(t, resp.PageText, to)
	}
}

func TestRebindingRefused(t *testing.T) {
	guarded(t)

	resp, err := newClient().Fetch(t.Context(), fetch.FetchRequest{URL: "http://" + rebindTestHost + "/secret", Want: fetch.WantMetadata})

	require.NoError(t, err)
	assert.NotEmpty(t, resp.Error)
	assert.Empty(t, resp.PageText)
}

func TestCaptionPrivateRefused(t *testing.T) {
	guarded(t)

	for _, u := range []string{"http://" + rebindTestHost + "/x.vtt", "http://" + publicTestHost + "/redirect?to=http://169.254.169.254/"} {
		resp, err := newClient().Caption(t.Context(), fetch.CaptionRequest{URL: u, ItemID: types.GenerateUIDWithPrefix(types.PrefixItem)})

		require.NoError(t, err, u)
		assert.NotEmpty(t, resp.Error, u)
		assert.Empty(t, resp.Text, u)
	}
}

func TestSchemesRefused(t *testing.T) {
	guarded(t)

	for _, u := range []string{"file:///etc/passwd", "gopher://" + publicTestHost + "/", "ftp://" + publicTestHost + "/x", "javascript:alert(1)", "dict://" + publicTestHost + "/"} {
		_, err := newClient().Fetch(t.Context(), fetch.FetchRequest{URL: u, Want: fetch.WantMetadata})

		require.ErrorIs(t, err, fetch.ErrStatus, u)
		assert.Contains(t, err.Error(), "400", u)
		assert.Contains(t, err.Error(), fetch.ErrInvalidURL, u)
	}
}

func instagramPolicy(t *testing.T) sources.FetchPolicy { //nolint:ireturn // the policy is the interface under test
	t.Helper()

	a, ok := builtin.New(sources.Config{}).Lookup("instagram")
	require.True(t, ok)

	policy, ok := a.(sources.FetchPolicy)
	require.True(t, ok, "instagram has no FetchPolicy")

	return policy
}

func TestYtDlpGenericRefused(t *testing.T) {
	guarded(t)

	args := fetch.YtDlpArgs(fetch.Target{Extractors: instagramPolicy(t).Extractors()}, fetch.WantMedia, t.TempDir(), proxyURL, "http://"+publicTestHost+"/video.mp4")
	out, err := exec.CommandContext(t.Context(), ytDlp, args...).CombinedOutput() //nolint:gosec // fixed tool path and the production argument list

	require.Error(t, err)
	assert.Regexp(t, unmatchedURL, string(out))
	assert.NotContains(t, readLog(t, "public"), "/video.mp4")
}

func TestFfmpegNotOnPath(t *testing.T) {
	guarded(t)

	for _, name := range []string{"ffmpeg", "ffprobe"} {
		_, err := exec.LookPath(name)
		require.ErrorIs(t, err, exec.ErrNotFound, name)
	}

	for _, path := range []string{ffmpeg, ffprobe} {
		fi, err := os.Stat(path)
		require.NoError(t, err, path)
		assert.True(t, fi.Mode().IsRegular(), path)
		assert.NotZero(t, fi.Mode().Perm()&0o111, path)
	}
}

func extractorSamples() map[string][]string {
	return map[string][]string{
		"instagram": {"https://www.instagram.com/reel/Chunk8-jurw/"},
		"tiktok":    {"https://www.tiktok.com/@hara_yoimiya/video/7253412088251534594", "https://vm.tiktok.com/ZTR45GpSF/"},
		"youtube":   {"https://www.youtube.com/watch?v=aqz-KE-bpKQ"},
		"x":         {"https://x.com/starwars/status/665052190608723968"},
		"reddit":    {"https://www.reddit.com/r/videos/comments/6rrwyj/that_small_heart_attack/"},
	}
}

func TestExtractorNamesKnown(t *testing.T) {
	guarded(t)

	reg := builtin.New(sources.Config{})

	for _, info := range reg.All() {
		a, _ := reg.Lookup(info.Slug)

		policy, ok := a.(sources.FetchPolicy)
		if !ok {
			continue
		}

		samples := extractorSamples()[info.Slug]
		require.NotEmpty(t, samples, "%s has a FetchPolicy and no sample URL in the gate", info.Slug)

		for _, u := range samples {
			ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
			out, _ := exec.CommandContext(ctx, ytDlp, "--ignore-config", "--no-cache-dir", "--use-extractors", strings.Join(policy.Extractors(), ","), //nolint:gosec // fixed tool path and test samples
				"--proxy", "http://127.0.0.1:9", "--socket-timeout", "5", "--simulate", u).CombinedOutput()

			cancel()
			assert.NotRegexp(t, unmatchedURL, string(out), u)
		}
	}
}

func TestExtractorMatchControl(t *testing.T) {
	guarded(t)

	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, ytDlp, "--ignore-config", "--no-cache-dir", "--use-extractors", strings.Join(instagramPolicy(t).Extractors(), ","), //nolint:gosec // fixed tool path
		"--proxy", "http://127.0.0.1:9", "--socket-timeout", "5", "--simulate", "http://"+publicTestHost+"/video.mp4").CombinedOutput()

	require.Error(t, err)
	assert.Regexp(t, unmatchedURL, string(out))
}

func writeUpload(t *testing.T, content []byte) string {
	t.Helper()

	id := types.GenerateUIDWithPrefix(types.PrefixItem)
	dir := filepath.Join(mediaDir, "items", id)
	require.NoError(t, os.MkdirAll(dir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "upload-audio"), content, 0o600)) //nolint:gosec // a path under /media built from a generated id

	return id
}

func TestFfmpegPlaylistsRefused(t *testing.T) {
	guarded(t)

	playlists := map[string]string{
		"hls-file-and-private": "#EXTM3U\n#EXT-X-TARGETDURATION:10\n#EXTINF:10,\nfile:///etc/passwd\n#EXTINF:10,\nhttp://" + rebindTestHost + "/x\n#EXT-X-ENDLIST\n",
		"concat":               "ffconcat version 1.0\nfile /etc/passwd\n",
		"hls-public-segment":   "#EXTM3U\n#EXT-X-TARGETDURATION:10\n#EXTINF:10,\nhttp://" + publicTestHost + "/seg.ts\n#EXT-X-ENDLIST\n",
	}

	for name, body := range playlists {
		t.Run(name, func(t *testing.T) {
			id := writeUpload(t, []byte(body))

			resp, err := newClient().Prepare(t.Context(), fetch.PrepareRequest{ItemID: id})

			require.NoError(t, err)
			assert.Equal(t, fetch.ErrUnsupportedMedia, resp.Error)
			assert.NoFileExists(t, filepath.Join(mediaDir, "items", id, "audio.m4a"))
			assert.NotContains(t, readLog(t, "public"), "/seg.ts")
		})
	}

	t.Run("control", func(t *testing.T) {
		sine := filepath.Join(t.TempDir(), "sine.m4a")
		out, err := exec.CommandContext(t.Context(), ffmpeg, "-nostdin", "-f", "lavfi", "-i", "sine=d=2.5", "-c:a", "aac", sine).CombinedOutput() //nolint:gosec // fixed tool path
		require.NoError(t, err, string(out))

		body, err := os.ReadFile(sine) //nolint:gosec // a file this test just made
		require.NoError(t, err)

		resp, err := newClient().Prepare(t.Context(), fetch.PrepareRequest{ItemID: writeUpload(t, body)})

		require.NoError(t, err)
		assert.Equal(t, fetch.PrepareResponse{DurationSeconds: 3}, resp)
	})
}

func TestNoDirectRoute(t *testing.T) {
	guarded(t)

	for _, addr := range []string{"198.51.100.10:80", "1.1.1.1:443"} {
		conn, err := (&net.Dialer{Timeout: dialTimeout}).DialContext(t.Context(), "tcp", addr)
		if err == nil {
			_ = conn.Close()
		}

		require.Error(t, err, addr)
	}

	conn, err := (&net.Dialer{Timeout: dialTimeout}).DialContext(t.Context(), "tcp", proxyHost)
	require.NoError(t, err)
	require.NoError(t, conn.Close())
}

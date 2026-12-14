package fetcher

import (
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	ytDlpPath   = "/usr/local/bin/yt-dlp"
	ffmpegPath  = "/opt/ffmpeg/bin/ffmpeg"
	ffprobePath = "/opt/ffmpeg/bin/ffprobe"
)

type registryResolver struct{ reg *sources.Registry }

func newResolver(reg *sources.Registry) registryResolver { return registryResolver{reg} }

func (r registryResolver) Target(raw string) (fetch.Target, error) {
	ref, err := r.reg.Parse(raw)
	if err != nil {
		return fetch.Target{}, err //nolint:wrapcheck // the registry error names the refusal
	}

	a, _ := r.reg.Lookup(ref.Platform)
	t := fetch.Target{Platform: ref.Platform, HasMedia: a.Info().HasMedia}

	if p, ok := a.(sources.FetchPolicy); ok {
		t.Extractors, t.Blocked = p.Extractors(), p.Blocked
	}

	return t, nil
}

func (r registryResolver) Final(location string) bool {
	ref, err := r.reg.Parse(location)

	return err == nil && !ref.NeedsResolve
}

func newFetchConfig(cfg *config.Configuration) fetch.Config {
	return fetch.Config{
		ServiceURL: cfg.Fetcher.URL,
		ProxyURL:   cfg.Fetcher.EgressProxyURL,
		MediaDir:   cfg.Media.Dir,
		Tools:      fetch.Tools{YtDlp: ytDlpPath, FFmpeg: ffmpegPath, FFprobe: ffprobePath, Run: fetch.ExecRun},
	}
}

package fetch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"time"
)

const (
	maxBody  = 16 << 10
	maxSlots = 4

	hopTimeout = 20 * time.Second
)

var itemID = regexp.MustCompile(`^itm_[0-9A-HJKMNP-TV-Z]{26}$`)

type Server struct {
	cfg   Config
	res   Resolver
	slots chan struct{}
	hc    *http.Client
}

func NewServer(c Config, r Resolver) *Server {
	if c.Tools.Run == nil {
		c.Tools.Run = ExecRun
	}

	return &Server{cfg: c, res: r, slots: make(chan struct{}, maxSlots), hc: newProxyClient(c.ProxyURL, hopTimeout)}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"ok":true}`)
	})
	mux.HandleFunc("POST "+pathFetch, s.limited(s.fetch))
	mux.HandleFunc("POST "+pathPrepare, s.limited(s.prepare))
	mux.HandleFunc("POST "+pathResolve, s.limited(s.resolve))
	mux.HandleFunc("POST "+pathCaption, s.limited(s.caption))

	return mux
}

func (s *Server) limited(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		select {
		case s.slots <- struct{}{}:
			defer func() { <-s.slots }()
		default:
			writeError(w, http.StatusServiceUnavailable, "busy")

			return
		}

		h(w, r)
	}
}

func (s *Server) fetch(w http.ResponseWriter, r *http.Request) {
	var req FetchRequest
	if !decode(w, r, &req) {
		return
	}

	if req.Want != WantMetadata && req.Want != WantMedia {
		writeError(w, http.StatusBadRequest, "bad_want")

		return
	}

	if (req.ItemID != "" || req.Want == WantMedia) && !itemID.MatchString(req.ItemID) {
		writeError(w, http.StatusBadRequest, "bad_item_id")

		return
	}

	target, err := s.res.Target(req.URL)
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrInvalidURL)

		return
	}

	resp := FetchResponse{FinalURL: req.URL, Platform: target.Platform}
	if target.HasMedia {
		s.fetchMedia(r.Context(), req, target, &resp)
	} else {
		s.addPage(r.Context(), &resp)
	}

	writeValue(w, resp)
}

func (s *Server) addPage(ctx context.Context, resp *FetchResponse) {
	page, text, finalURL, err := fetchPage(ctx, s.hc, resp.FinalURL)
	if finalURL != "" {
		resp.FinalURL = finalURL
	}

	if err != nil {
		if len(resp.Entries) == 0 {
			resp.Kind, resp.Error = "", errorCode(err)
		}

		return
	}

	if len(resp.Entries) == 0 {
		resp.Kind = kindPage
	}

	resp.Page, resp.PageText = &page, text
}

func (s *Server) itemDir(id string) string {
	return filepath.Join(s.cfg.MediaDir, "items", filepath.Base(id))
}

func (s *Server) rel(path string) string {
	r, err := filepath.Rel(s.cfg.MediaDir, path)
	if err != nil {
		return path
	}

	return filepath.ToSlash(r)
}

func (s *Server) resolve(w http.ResponseWriter, r *http.Request) {
	var req ResolveRequest
	if !decode(w, r, &req) {
		return
	}

	if _, err := s.res.Target(req.URL); err != nil {
		writeError(w, http.StatusBadRequest, ErrInvalidURL)

		return
	}

	finalURL, err := resolve(r.Context(), s.hc, s.res, req.URL)
	if err != nil {
		writeValue(w, ResolveResponse{Error: errorCode(err)})

		return
	}

	writeValue(w, ResolveResponse{FinalURL: finalURL})
}

func (s *Server) prepare(w http.ResponseWriter, r *http.Request) {
	var req PrepareRequest
	if !decode(w, r, &req) {
		return
	}

	if !itemID.MatchString(req.ItemID) {
		writeError(w, http.StatusBadRequest, "bad_item_id")

		return
	}

	dir := s.itemDir(req.ItemID)

	seconds, truncated, err := prepareAudio(r.Context(), s.cfg.Tools, filepath.Join(dir, uploadAudioName), filepath.Join(dir, audioName))

	switch {
	case errors.Is(err, codeError(ErrUnsupportedMedia)):
		writeError(w, http.StatusUnprocessableEntity, ErrUnsupportedMedia)
	case err != nil:
		writeValue(w, PrepareResponse{Error: errorCode(err)})
	default:
		writeValue(w, PrepareResponse{DurationSeconds: seconds, Truncated: truncated})
	}
}

func (s *Server) caption(w http.ResponseWriter, r *http.Request) {
	var req CaptionRequest
	if !decode(w, r, &req) {
		return
	}

	if u, err := url.Parse(req.URL); err != nil || checkTarget(u) != nil {
		writeError(w, http.StatusBadRequest, ErrInvalidURL)

		return
	}

	if !itemID.MatchString(req.ItemID) {
		writeError(w, http.StatusBadRequest, "bad_item_id")

		return
	}

	text, err := fetchCaption(r.Context(), s.hc, req.URL)
	if err != nil {
		writeValue(w, CaptionResponse{Error: errorCode(err)})

		return
	}

	writeValue(w, CaptionResponse{Text: text})
}

func decode[T any](w http.ResponseWriter, r *http.Request, v *T) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(v); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			writeError(w, http.StatusBadRequest, "body_too_large")
		} else {
			writeError(w, http.StatusBadRequest, "bad_json")
		}

		return false
	}

	return true
}

func writeError[C ~string](w http.ResponseWriter, status int, code C) {
	writeJSON(w, status, fmt.Sprintf(`{"error":%q}`, code))
}

func writeValue[T any](w http.ResponseWriter, v T) {
	b, err := json.Marshal(v)
	if err != nil {
		writeError(w, http.StatusInternalServerError, ErrFetchFailed)

		return
	}

	writeJSON(w, http.StatusOK, string(b))
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body+"\n")
}

package fcm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/samber/lo"
	"go.uber.org/fx"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/omkar273/snipple/server/pkg/notifications"
)

const (
	channel        = "fcm"
	scope          = "https://www.googleapis.com/auth/firebase.messaging"
	defaultBaseURL = "https://fcm.googleapis.com"
	defaultTimeout = 10 * time.Second
	maxTitle       = 65
	maxBody        = 200
	maxResponse    = 1 << 20
)

type Config struct {
	ProjectID          string
	ServiceAccountJSON []byte
	BaseURL            string
	Timeout            time.Duration
	HTTPClient         *http.Client
}

type Sender struct {
	url     string
	timeout time.Duration
	client  *http.Client
}

var _ notifications.Sender = (*Sender)(nil)

func New(cfg Config) (*Sender, error) {
	if cfg.ProjectID == "" {
		return nil, nil //nolint:nilnil // an empty project means push is off
	}

	base := cfg.BaseURL
	if base == "" {
		base = defaultBaseURL
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}

	client := cfg.HTTPClient
	if client == nil {
		creds, err := google.CredentialsFromJSONWithType(context.Background(), cfg.ServiceAccountJSON, google.ServiceAccount, scope) //nolint:forbidigo // New takes no context; the token source fetches lazily
		if err != nil {
			return nil, fmt.Errorf("fcm: service account: %w", err)
		}

		client = oauth2.NewClient(context.Background(), creds.TokenSource) //nolint:forbidigo // the client outlives start-up
		client.Timeout = timeout
	}

	return &Sender{
		url:     strings.TrimRight(base, "/") + "/v1/projects/" + cfg.ProjectID + "/messages:send",
		timeout: timeout,
		client:  client,
	}, nil
}

type androidNotification struct {
	ChannelID string `json:"channel_id"`
	Tag       string `json:"tag"`
}

type android struct {
	Priority     string              `json:"priority"`
	Notification androidNotification `json:"notification"`
}

type notification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type message struct {
	Token        string            `json:"token"`
	Notification notification      `json:"notification"`
	Android      android           `json:"android"`
	Data         map[string]string `json:"data"`
}

type detail struct {
	ErrorCode string `json:"errorCode"`
}

type response struct {
	Error struct {
		Status  string   `json:"status"`
		Message string   `json:"message"`
		Details []detail `json:"details"`
	} `json:"error"`
}

var errChannel = errors.New("fcm: unsupported channel")

func (s *Sender) Send(ctx context.Context, to notifications.Recipient, m notifications.Message) (notifications.Outcome, error) {
	if to.Channel != channel {
		return notifications.OutcomeFailed, fmt.Errorf("%w %q", errChannel, to.Channel)
	}

	body, err := json.Marshal(map[string]message{"message": {
		Token:        to.Address,
		Notification: notification{Title: truncate(m.Title, maxTitle), Body: truncate(m.Body, maxBody)},
		Android:      android{Priority: "high", Notification: androidNotification{ChannelID: m.AndroidChannel, Tag: m.ID}},
		Data:         m.Data,
	}})
	if err != nil {
		return notifications.OutcomeFailed, fmt.Errorf("fcm: encode: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	rep, err := s.post(ctx, body)
	if err != nil {
		return notifications.OutcomeFailed, err
	}

	return classify(rep.code, rep.raw)
}

type reply struct {
	code int
	raw  []byte
}

func (s *Sender) post(ctx context.Context, body []byte) (reply, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(body))
	if err != nil {
		return reply{}, fmt.Errorf("fcm: request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return reply{}, fmt.Errorf("fcm: send: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
	if err != nil {
		return reply{}, fmt.Errorf("fcm: read response (http %d): %w", resp.StatusCode, err)
	}

	return reply{code: resp.StatusCode, raw: raw}, nil
}

func classify(code int, raw []byte) (notifications.Outcome, error) {
	if code == http.StatusOK {
		return notifications.OutcomeDelivered, nil
	}

	var r response
	_ = json.Unmarshal(raw, &r)

	switch {
	case code == http.StatusNotFound,
		hasErrorCode(r, "UNREGISTERED"),
		code == http.StatusBadRequest && r.Error.Status == "INVALID_ARGUMENT" && strings.Contains(r.Error.Message, "registration token"):
		return notifications.OutcomeGone, nil
	}

	return notifications.OutcomeFailed, fmt.Errorf("fcm: http %d status %q", code, r.Error.Status) //nolint:err113 // carries the status, never the token
}

func hasErrorCode(r response, code string) bool {
	return lo.SomeBy(r.Error.Details, func(d detail) bool { return d.ErrorCode == code })
}

func truncate(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}

	return string(r[:limit-1]) + "…"
}

func Module() fx.Option { return fx.Module("notifications/fcm", fx.Provide(New)) } //nolint:ireturn // fx modules are only available as fx.Option

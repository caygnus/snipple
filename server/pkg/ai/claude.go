package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const (
	claudeTimeout    = 90 * time.Second
	defaultMaxTokens = 2048
)

func (c *Client) Understand(ctx context.Context, r Request) (Response, error) {
	if err := c.admit(ctx); err != nil {
		return Response{}, err
	}
	if r.JSONSchema == nil {
		return Response{}, fmt.Errorf("%w: understand", errBadRequest)
	}

	return c.run(ctx, r)
}

func messageParams(r Request) anthropic.MessageNewParams {
	blocks := make([]anthropic.ContentBlockParamUnion, 0, len(r.Images)+1)
	for _, img := range r.Images {
		blocks = append(blocks, anthropic.NewImageBlockBase64(http.DetectContentType(img), base64.StdEncoding.EncodeToString(img)))
	}
	blocks = append(blocks, anthropic.NewTextBlock(r.Prompt))
	params := anthropic.MessageNewParams{
		Model:     r.Model,
		MaxTokens: int64(defaultMaxTokens),
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(blocks...)},
	}
	if r.MaxTokens > 0 {
		params.MaxTokens = int64(r.MaxTokens)
	}
	if r.System != "" {
		params.System = []anthropic.TextBlockParam{{Text: r.System}}
	}
	if r.JSONSchema != nil {
		params.OutputConfig.Format = anthropic.JSONOutputFormatParam{Schema: r.JSONSchema}
	}
	if r.Effort != "" {
		params.OutputConfig.Effort = anthropic.OutputConfigEffort(r.Effort)
	}

	return params
}

func (c *Client) Complete(ctx context.Context, r Request) (Response, error) {
	if err := c.admit(ctx); err != nil {
		return Response{}, err
	}

	return c.run(ctx, r)
}

func (c *Client) run(ctx context.Context, r Request) (Response, error) {
	resp, err := c.complete(ctx, r)
	c.settle(err, resp.Refused)

	return resp, err
}

func (c *Client) complete(ctx context.Context, r Request) (Response, error) {
	params := messageParams(r)

	client := anthropic.NewClient(
		option.WithBaseURL(c.cfg.BaseURL),
		option.WithAPIKey(c.cfg.APIKey),
		option.WithMaxRetries(1),
		option.WithRequestTimeout(claudeTimeout),
		option.WithHTTPClient(c.cfg.HTTP),
	)
	start := c.cfg.Now()
	msg, err := client.Messages.New(ctx, params)
	if err != nil {
		if apiErr, ok := errors.AsType[*anthropic.Error](err); ok {
			if cerr := classify(apiErr.StatusCode, "claude request rejected"); cerr != nil {
				return Response{}, cerr
			}
		}

		return Response{}, fmt.Errorf("%w: %w", errTransient, err)
	}

	resp := Response{Usage: c.usage(r.Model, msg.Usage.InputTokens, msg.Usage.OutputTokens, 0, c.cfg.Now().Sub(start))}
	resp.Text = firstText(msg)
	if err := c.record(ctx, resp.Usage); err != nil {
		return resp, err
	}

	return finish(resp, msg.StopReason, r.JSONSchema != nil)
}

func firstText(msg *anthropic.Message) string {
	for i := range msg.Content {
		if msg.Content[i].Type == "text" {
			return msg.Content[i].Text
		}
	}

	return ""
}

func finish(resp Response, stop anthropic.StopReason, wantJSON bool) (Response, error) {
	if stop == anthropic.StopReasonRefusal {
		resp.Refused = true

		return resp, nil
	}
	if stop == anthropic.StopReasonMaxTokens {
		return resp, fmt.Errorf("%w: invalid output: stopped at max_tokens", ErrPermanent)
	}
	if wantJSON {
		if !json.Valid([]byte(resp.Text)) {
			return resp, fmt.Errorf("%w: invalid output: reply is not json", ErrPermanent)
		}
		resp.JSON = json.RawMessage(resp.Text)
	}

	return resp, nil
}

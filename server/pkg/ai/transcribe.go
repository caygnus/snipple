package ai

import (
	"context"
	"encoding/base64"
	"time"

	"github.com/shopspring/decimal"
)

const transcribeTimeout = 120 * time.Second

type transcribeRequest struct {
	Audio     string `json:"audio"`
	MediaType string `json:"mediaType"`
}

type transcribeResponse struct {
	Text              string          `json:"text"`
	Language          string          `json:"language"`
	DurationInSeconds decimal.Decimal `json:"durationInSeconds"`
}

func (c *Client) Transcribe(ctx context.Context, model string, audio []byte, mediaType string) (Transcript, error) {
	if err := c.admit(ctx); err != nil {
		return Transcript{}, err
	}
	t, err := c.transcribe(ctx, model, audio, mediaType)
	c.settle(err, false)

	return t, err
}

func (c *Client) transcribe(ctx context.Context, model string, audio []byte, mediaType string) (Transcript, error) {
	headers := map[string]string{
		"ai-model-id": model,
		"ai-transcription-model-specification-version": "4",
	}
	start := c.cfg.Now()
	var out transcribeResponse
	body := transcribeRequest{Audio: base64.StdEncoding.EncodeToString(audio), MediaType: mediaType}
	if err := c.post(ctx, "/v4/ai/transcription-model", headers, transcribeTimeout, "unsupported audio", body, &out); err != nil {
		return Transcript{}, err
	}
	u := c.usage(model, 0, 0, int(out.DurationInSeconds.Ceil().IntPart()), c.cfg.Now().Sub(start))
	t := Transcript{Text: out.Text, Language: out.Language, Usage: u}

	return t, c.record(ctx, u)
}

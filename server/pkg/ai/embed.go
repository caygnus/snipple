package ai

import (
	"context"
	"encoding/base64"
	"fmt"
	"math"
	"time"

	"github.com/shopspring/decimal"
)

const (
	embedBatch   = 128
	embedDims    = 1024
	embedTimeout = 30 * time.Second
)

type embedRequest struct {
	Model     string   `json:"model"`
	Input     []string `json:"input"`
	InputType string   `json:"input_type,omitempty"`
}

type embedResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"` //nolint:forbidigo // embedding vectors are floats
	} `json:"data"`
	Usage struct {
		TotalTokens int64 `json:"total_tokens"`
	} `json:"usage"`
}

func (c *Client) Embed(ctx context.Context, model string, texts []string, inputType string) ([][]float32, Usage, error) { //nolint:forbidigo // embedding vectors are floats
	if err := c.admit(ctx); err != nil {
		return nil, Usage{}, err
	}
	vectors, total, err := c.embed(ctx, model, texts, inputType)
	c.settle(err, false)

	return vectors, total, err
}

func (c *Client) embed(ctx context.Context, model string, texts []string, inputType string) ([][]float32, Usage, error) { //nolint:forbidigo // embedding vectors are floats
	var (
		vectors [][]float32 //nolint:forbidigo // embedding vectors are floats
		total   Usage
	)
	for start := 0; start < len(texts); start += embedBatch {
		end := min(start+embedBatch, len(texts))
		began := c.cfg.Now()
		var out embedResponse
		if err := c.post(ctx, "/v1/embeddings", nil, embedTimeout, "embeddings request rejected",
			embedRequest{Model: model, Input: texts[start:end], InputType: inputType}, &out); err != nil {
			return nil, total, err
		}
		u := c.usage(model, out.Usage.TotalTokens, 0, 0, c.cfg.Now().Sub(began))
		total.Model, total.Duration = u.Model, total.Duration+u.Duration
		total.InputTokens += u.InputTokens
		total.CostMicros += u.CostMicros
		if err := c.record(ctx, u); err != nil {
			return nil, total, err
		}
		if len(out.Data) != end-start {
			return nil, total, fmt.Errorf("%w: invalid output: got %d embeddings for %d inputs", ErrPermanent, len(out.Data), end-start)
		}
		for _, d := range out.Data {
			if len(d.Embedding) != embedDims {
				return nil, total, fmt.Errorf("%w: invalid output: embedding has %d dimensions, want %d", ErrPermanent, len(d.Embedding), embedDims)
			}
			vectors = append(vectors, normalise(d.Embedding))
		}
	}

	return vectors, total, nil
}

func normalise(v []float32) []float32 { //nolint:forbidigo // embedding vectors are floats
	var sum float64 //nolint:forbidigo // vector norm
	for _, x := range v {
		sum += float64(x) * float64(x) //nolint:forbidigo // vector norm
	}
	norm := math.Sqrt(sum)
	if norm == 0 {
		return v
	}
	out := make([]float32, len(v)) //nolint:forbidigo // embedding vectors are floats
	for i, x := range v {
		out[i] = float32(float64(x) / norm) //nolint:forbidigo // embedding vectors are floats
	}

	return out
}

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

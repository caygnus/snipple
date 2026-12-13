package ai

import (
	"context"
	"fmt"
	"math"
	"time"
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

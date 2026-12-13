package ai

import (
	"context"

	"github.com/google/uuid"

	"github.com/omkar273/snipple/server/internal/domain/ports"
)

type Client struct{}

func NewClient() *Client { return &Client{} }

func (*Client) Complete(context.Context, ports.CompleteRequest) (ports.CompleteResponse, error) {
	return ports.CompleteResponse{}, ports.ErrAIDisabled
}

func (*Client) Embed(context.Context, []string, ports.EmbedKind) ([][]float32, error) { //nolint:forbidigo // embedding vectors are floats
	return nil, ports.ErrAIDisabled
}

func (*Client) Transcribe(context.Context, string, uuid.UUID) (ports.Transcript, error) {
	return ports.Transcript{}, ports.ErrAIDisabled
}

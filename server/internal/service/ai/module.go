// Package ai is the ai lane's module; Phase A ships a stub of its port.
package ai

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/fx"

	"github.com/caygnus/snipple/server/internal/domain/ports"
)

// Client is the Phase A stub of ports.AI; its lane replaces the bodies.
type Client struct{}

// NewClient builds the stub.
func NewClient() *Client { return &Client{} }

// Complete refuses: AI stays off until Lane 1 fills the client.
func (*Client) Complete(context.Context, ports.CompleteRequest) (ports.CompleteResponse, error) {
	return ports.CompleteResponse{}, ports.ErrAIDisabled
}

// Embed refuses, like Complete.
func (*Client) Embed(context.Context, []string, ports.EmbedKind) ([][]float32, error) { //nolint:forbidigo // embedding vectors are floats
	return nil, ports.ErrAIDisabled
}

// Transcribe refuses, like Complete.
func (*Client) Transcribe(context.Context, string, uuid.UUID) (ports.Transcript, error) {
	return ports.Transcript{}, ports.ErrAIDisabled
}

// Module provides the ai lane's parts; the lane adds its handlers, routes, workers and jobs here.
func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("ai", fx.Provide(fx.Annotate(NewClient, fx.As(new(ports.AI)))))
}

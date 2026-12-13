// Package notifications is the push interface: one Send for every channel. Each channel's block
// (fcm, telegram) provides its concrete type, never Sender, so two blocks cannot both provide it.
package notifications

import "context"

type Recipient struct {
	Channel string
	Address string
}

type Message struct {
	Title, Body    string
	Data           map[string]string
	AndroidChannel string
	ID             string
}

type Outcome string

// The outcomes of a send; gone means the address is dead and should be dropped.
const (
	OutcomeDelivered Outcome = "delivered"
	OutcomeGone      Outcome = "gone"
	OutcomeFailed    Outcome = "failed"
)

type Sender interface {
	Send(ctx context.Context, to Recipient, m Message) (Outcome, error)
}

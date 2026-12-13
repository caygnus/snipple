// Package notifications is the push interface: one Send for every channel. Each channel's block
// (fcm, telegram) provides its concrete type, never Sender, so two blocks cannot both provide it.
package notifications

import "context"

// Recipient is where a message goes: Channel is fcm or telegram, Address a token or a chat id.
type Recipient struct {
	Channel string
	Address string
}

// Message is what to send.
type Message struct {
	Title, Body    string
	Data           map[string]string
	AndroidChannel string
	ID             string
}

// Outcome is what happened to one send.
type Outcome string

// The outcomes of a send; gone means the address is dead and should be dropped.
const (
	OutcomeDelivered Outcome = "delivered"
	OutcomeGone      Outcome = "gone"
	OutcomeFailed    Outcome = "failed"
)

// Sender sends one message.
type Sender interface {
	Send(ctx context.Context, to Recipient, m Message) (Outcome, error)
}

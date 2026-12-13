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

const (
	OutcomeDelivered Outcome = "delivered"
	OutcomeGone      Outcome = "gone"
	OutcomeFailed    Outcome = "failed"
)

type Sender interface {
	Send(ctx context.Context, to Recipient, m Message) (Outcome, error)
}

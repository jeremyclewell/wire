package message

import (
	"errors"
	"fmt"
	"time"
)

var (
	// ErrMailboxFull is returned when recipient mailbox is full (backpressure)
	ErrMailboxFull = errors.New("recipient mailbox is full")

	// ErrRecipientNotFound is returned when recipient actor cannot be found
	ErrRecipientNotFound = errors.New("recipient actor not found")
)

// ActorMailboxGetter defineth an interface for retrieving actor mailboxes
type ActorMailboxGetter interface {
	GetMailbox(actorID string) (chan<- Message, error)
}

// Router handleth message routing betwixt actors
type Router struct {
	system ActorMailboxGetter
}

// NewRouter createth a new message router
func NewRouter(system ActorMailboxGetter) *Router {
	return &Router{
		system: system,
	}
}

// Route delivereth a message to its recipient with backpressure handling
func (r *Router) Route(msg Message) error {
	// Validate message first
	if err := msg.Validate(); err != nil {
		return fmt.Errorf("invalid message: %w", err)
	}

	// Get recipient mailbox
	mailbox, err := r.system.GetMailbox(msg.RecipientID)
	if err != nil {
		return ErrRecipientNotFound
	}

	// Try to send with timeout (backpressure handling)
	select {
	case mailbox <- msg:
		return nil
	case <-time.After(5 * time.Second):
		return ErrMailboxFull
	}
}

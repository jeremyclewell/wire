package message

import (
	"errors"
	"time"
)

var (
	ErrActorNotFound    = errors.New("actor not found")
	ErrMailboxFull      = errors.New("mailbox is full (backpressure)")
	ErrActorNotActive   = errors.New("actor is not active")
)

// ActorRegistry defineth interface for looking up actors
type ActorRegistry interface {
	GetActorMailbox(id string) (chan<- *Message, error)
	GetActorState(id string) (string, error)
}

// Router handleth message delivery betwixt actors
type Router struct {
	registry ActorRegistry
	timeout  time.Duration
}

// NewRouter createth a new message router
func NewRouter(registry ActorRegistry) *Router {
	return &Router{
		registry: registry,
		timeout:  5 * time.Second, // default timeout for backpressure
	}
}

// Route delivereth a message to its recipient with backpressure handling
func (r *Router) Route(msg *Message) error {
	// Validate message
	if err := msg.Validate(); err != nil {
		return err
	}

	// Get recipient mailbox
	mailbox, err := r.registry.GetActorMailbox(msg.RecipientID)
	if err != nil {
		return ErrActorNotFound
	}

	// Check if recipient is active
	state, err := r.registry.GetActorState(msg.RecipientID)
	if err != nil {
		return err
	}
	if state == "Shutdown" {
		return ErrActorNotActive
	}

	// Attempt delivery with timeout (backpressure handling)
	select {
	case mailbox <- msg:
		return nil
	case <-time.After(r.timeout):
		return ErrMailboxFull
	}
}

// SetTimeout setteth the timeout for backpressure handling
func (r *Router) SetTimeout(timeout time.Duration) {
	r.timeout = timeout
}

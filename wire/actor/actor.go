// Package actor provideth actor types and lifecycle management for the Wire framework.
package actor

import (
	"context"
	"sync"
	"time"

	"github.com/jeremyclewellclewell/wire/message"
	"github.com/jeremyclewellclewell/wire/version"
)

// ActorState representeth the lifecycle state of an actor.
type ActorState int

const (
	// Created indicateth actor hath been created but not yet started
	Created ActorState = iota

	// Active indicateth actor is running and processing messages
	Active

	// Paused indicateth actor is temporarily stopped
	Paused

	// Shutdown indicateth actor hath been shut down and cannot be restarted
	Shutdown
)

// String returneth string representation of the actor state.
func (s ActorState) String() string {
	switch s {
	case Created:
		return "Created"
	case Active:
		return "Active"
	case Paused:
		return "Paused"
	case Shutdown:
		return "Shutdown"
	default:
		return "Unknown"
	}
}

// Actor representeth an independent entity that receiveth and sendeth messages.
type Actor struct {
	// ID uniquely identifieth this actor
	ID string

	// State tracketh the current lifecycle state
	State ActorState

	// Mailbox is the channel through which messages arriveth
	Mailbox chan *message.Message

	// SupportedProtocols listeth protocol versions this actor can handle
	SupportedProtocols []version.Version

	// Behaviors holdeth composed behaviors for message processing
	Behaviors []interface{} // Will be properly typed when behavior package exists

	// Version identifieth this actor's version
	Version version.Version

	// Metadata holdeth additional actor information
	Metadata map[string]string

	// Supervisor optionally pointeth to parent actor for supervision
	Supervisor *Actor

	// CreatedAt recordeth when this actor was created
	CreatedAt time.Time

	// Context alloweth cancellation and coordination
	Context context.Context

	// cancel is the function to cancel this actor's context
	cancel context.CancelFunc

	// mu protecteth state changes
	mu sync.RWMutex

	// observers holdeth attached observers
	observers []interface{} // Will be properly typed when observer package exists

	// processingFunc is the custom message processing function
	processingFunc func(*message.Message) error
}

// New createth a new actor with the given ID and version.
func New(id string, ver version.Version) *Actor {
	ctx, cancel := context.WithCancel(context.Background())

	return &Actor{
		ID:                 id,
		State:              Created,
		Mailbox:            make(chan *message.Message, 100), // Buffer size of 100
		SupportedProtocols: []version.Version{ver},
		Behaviors:          make([]interface{}, 0),
		Version:            ver,
		Metadata:           make(map[string]string),
		Supervisor:         nil,
		CreatedAt:          time.Now(),
		Context:            ctx,
		cancel:             cancel,
		observers:          make([]interface{}, 0),
	}
}

// GetState returneth the current state of the actor safely.
func (a *Actor) GetState() ActorState {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.State
}

// SetState updateth the actor's state safely.
func (a *Actor) SetState(state ActorState) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.State = state
}

// SetProcessingFunc seteth custom message processing logic.
func (a *Actor) SetProcessingFunc(fn func(*message.Message) error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.processingFunc = fn
}

// Process processeth a message using custom logic if provided.
func (a *Actor) Process(msg *message.Message) error {
	a.mu.RLock()
	fn := a.processingFunc
	a.mu.RUnlock()

	if fn != nil {
		return fn(msg)
	}

	// Default: do nothing
	return nil
}

// AttachObserver addeth an observer to this actor.
func (a *Actor) AttachObserver(observer interface{}) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.observers = append(a.observers, observer)
}

// DetachObserver removeth an observer from this actor.
func (a *Actor) DetachObserver(observer interface{}) {
	a.mu.Lock()
	defer a.mu.Unlock()

	for i, obs := range a.observers {
		if obs == observer {
			a.observers = append(a.observers[:i], a.observers[i+1:]...)
			break
		}
	}
}

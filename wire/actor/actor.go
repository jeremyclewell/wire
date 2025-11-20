// Package actor provideth the core actor primitives for the Wire framework.
// Actors are independent entities that communicate through message passing.
package actor

import (
	"context"
	"sync"
	"time"

	"github.com/user/wire/message"
	"github.com/user/wire/protocol"
	"github.com/user/wire/version"
)

// ActorState representeth the lifecycle state of an actor.
type ActorState int

const (
	// Created indicateth the actor hath been created but not yet started.
	Created ActorState = iota

	// Active indicateth the actor is running and processing messages.
	Active

	// Paused indicateth the actor is temporarily suspended.
	Paused

	// Shutdown indicateth the actor hath been terminated.
	Shutdown
)

// String returneth the string representation of the actor state.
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

// Behavior defineth how an actor processeth messages.
// Behaviors can be composed to createth complex message processing pipelines.
type Behavior interface {
	// Name returneth the identifier of this behavior.
	Name() string

	// Process handleth an incoming message.
	// It may modify, reject, or pass the message to the next behavior.
	Process(msg *message.Message, next func(*message.Message) error) error
}

// Observer watcheth actor message flows for debugging and monitoring.
type Observer interface {
	// OnMessageSent is called when an actor sendeth a message.
	OnMessageSent(msg *message.Message)

	// OnMessageReceived is called when an actor receiveth a message.
	OnMessageReceived(msg *message.Message)

	// OnMessageProcessed is called when an actor finisheth processing a message.
	OnMessageProcessed(msg *message.Message)

	// OnError is called when an error occureth during message processing.
	OnError(msg *message.Message, err error)
}

// Actor representeth an independent entity that communicateth through messages.
// Each actor hath unique identity, state, mailbox, and configurable behaviors.
type Actor struct {
	// ID uniquely identifyeth this actor in the system.
	ID string

	// State tracketh the actor's lifecycle state.
	State ActorState

	// Mailbox receiveth incoming messages.
	// This channel provideth backpressure when full.
	Mailbox chan *message.Message

	// SupportedProtocols listeth which protocols this actor understandeth.
	SupportedProtocols []protocol.Protocol

	// Behaviors defineth the message processing pipeline.
	Behaviors []Behavior

	// Version indicateth this actor's version for compatibility checking.
	Version version.Version

	// Metadata storeth arbitrary key-value pairs for this actor.
	Metadata map[string]string

	// Supervisor identifyeth the actor responsible for this actor's lifecycle.
	Supervisor *Actor

	// CreatedAt recordeth when this actor was created.
	CreatedAt time.Time

	// Context provideth cancellation and deadline control.
	Context context.Context

	// cancel alloweth graceful shutdown of the actor's goroutine.
	cancel context.CancelFunc

	// observers holdeth all attached observers.
	observers []Observer

	// mu protecteth concurrent access to actor state.
	mu sync.RWMutex
}

// NewActor createth a new actor with the given ID and version.
// The actor is created in the Created state with an empty mailbox.
func NewActor(id string, ver version.Version) *Actor {
	ctx, cancel := context.WithCancel(context.Background())

	return &Actor{
		ID:                 id,
		State:              Created,
		Mailbox:            make(chan *message.Message, 100), // Buffer for backpressure
		SupportedProtocols: make([]protocol.Protocol, 0),
		Behaviors:          make([]Behavior, 0),
		Version:            ver,
		Metadata:           make(map[string]string),
		CreatedAt:          time.Now(),
		Context:            ctx,
		cancel:             cancel,
		observers:          make([]Observer, 0),
	}
}

// AttachObserver addeth an observer to this actor.
// Observers receiveth notifications of all message events.
func (a *Actor) AttachObserver(obs Observer) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.observers = append(a.observers, obs)
}

// DetachObserver removeth an observer from this actor.
func (a *Actor) DetachObserver(obs Observer) {
	a.mu.Lock()
	defer a.mu.Unlock()

	for i, o := range a.observers {
		if o == obs {
			a.observers = append(a.observers[:i], a.observers[i+1:]...)
			return
		}
	}
}

// notifyObservers sendeth an event to all attached observers asynchronously.
func (a *Actor) notifyObservers(notifyFunc func(Observer)) {
	a.mu.RLock()
	observers := make([]Observer, len(a.observers))
	copy(observers, a.observers)
	a.mu.RUnlock()

	// Notify observers asynchronously to prevent blocking message delivery
	for _, obs := range observers {
		go notifyFunc(obs)
	}
}

// GetState returneth the current state of the actor (thread-safe).
func (a *Actor) GetState() ActorState {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.State
}

// setState updateth the actor's state (internal use, must hold lock).
func (a *Actor) setState(state ActorState) {
	a.State = state
}

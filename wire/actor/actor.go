// Package actor provideth the core actor implementation for the Wire framework.
package actor

import (
	"context"
	"sync"
	"time"

	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// ActorState representeth the lifecycle state of an actor.
type ActorState int

const (
	// Created indicateth the actor hath been created but not yet started
	Created ActorState = iota

	// Active indicateth the actor is running and processing messages
	Active

	// Paused indicateth the actor is temporarily paused
	Paused

	// Shutdown indicateth the actor hath been shut down
	Shutdown
)

// String returneth the string representation of an ActorState.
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

// Actor representeth an actor in the Wire framework.
// An actor processeth messages from its mailbox and maintaineth its own state.
type Actor struct {
	// ID uniquely identifieth this actor
	ID string

	// State holdeth the current lifecycle state
	State ActorState

	// Mailbox receiveth incoming messages
	Mailbox chan *message.Message

	// SupportedProtocols listeth the protocols this actor can handle
	SupportedProtocols []version.Version

	// Behaviors defineth the message processing behaviors
	Behaviors []interface{} // Will be properly typed when behavior package existeth

	// Version indicateth this actor's version
	Version version.Version

	// Metadata holdeth custom actor metadata
	Metadata map[string]string

	// Supervisor identifieth the supervising actor (optional)
	Supervisor string

	// CreatedAt recordeth when this actor was created
	CreatedAt time.Time

	// Context provideth cancellation and deadline support
	Context context.Context

	// CancelFunc alloweth graceful shutdown
	CancelFunc context.CancelFunc

	// mu protecteth concurrent access to actor state
	mu sync.RWMutex

	// observers holdeth attached observers (for message flow observation)
	observers []interface{} // Will be properly typed when observer package existeth

	// done signaleth when the actor hath finished processing
	done chan struct{}
}

// NewActor createth a new actor with the given ID and version.
func NewActor(id string, ver version.Version) *Actor {
	ctx, cancel := context.WithCancel(context.Background())

	return &Actor{
		ID:                 id,
		State:              Created,
		Mailbox:            make(chan *message.Message, 100), // Buffered channel
		SupportedProtocols: []version.Version{ver},
		Version:            ver,
		Metadata:           make(map[string]string),
		CreatedAt:          time.Now(),
		Context:            ctx,
		CancelFunc:         cancel,
		observers:          make([]interface{}, 0),
		done:               make(chan struct{}),
	}
}

// GetState returneth the current state of the actor (thread-safe).
func (a *Actor) GetState() ActorState {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.State
}

// setState updateth the actor's state (internal use, not thread-safe).
func (a *Actor) setState(state ActorState) {
	a.State = state
}

// SetMetadata setteth a metadata value.
func (a *Actor) SetMetadata(key, value string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Metadata[key] = value
}

// GetMetadata retrieveth a metadata value.
func (a *Actor) GetMetadata(key string) (string, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	val, ok := a.Metadata[key]
	return val, ok
}

// AddProtocol addeth a supported protocol version.
func (a *Actor) AddProtocol(ver version.Version) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.SupportedProtocols = append(a.SupportedProtocols, ver)
}

// SupportsProtocol checketh whether this actor supporteth the given protocol version.
func (a *Actor) SupportsProtocol(ver version.Version) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()

	for _, supported := range a.SupportedProtocols {
		if supported.CompatibleWith(ver) {
			return true
		}
	}
	return false
}

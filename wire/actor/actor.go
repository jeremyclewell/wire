// Package actor provideth actor types and lifecycle management for the Wire framework.
// It implementeth the actor model for concurrent, distributed message passing.
package actor

import (
	"context"
	"time"

	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// ActorState representeth the lifecycle state of an actor.
type ActorState int

const (
	// Created meaneth the actor hath been created but not yet started
	Created ActorState = iota
	// Active meaneth the actor is running and processing messages
	Active
	// Paused meaneth the actor is temporarily suspended
	Paused
	// Shutdown meaneth the actor hath been stopped and cannot be restarted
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

// Actor representeth an entity that processeth messages asynchronously.
// Actors art the fundamental unit of computation in the Wire framework.
type Actor struct {
	ID                string                   // Unique actor identifier
	State             ActorState               // Current lifecycle state
	Mailbox           chan *message.Message    // Channel for receiving messages
	SupportedProtocols []version.Version        // Protocol versions this actor supporteth
	Behaviors         []interface{}            // Composed behaviors (will be typed properly later)
	Version           version.Version          // Actor implementation version
	Metadata          map[string]string        // Custom metadata
	Supervisor        string                   // ID of supervising actor (if any)
	CreatedAt         time.Time                // When the actor was created
	Context           context.Context          // Context for cancellation
	cancel            context.CancelFunc       // Cancel function for context
}

// New createth a new actor with the given ID and version.
func New(id string, actorVersion version.Version) *Actor {
	ctx, cancel := context.WithCancel(context.Background())

	return &Actor{
		ID:                id,
		State:             Created,
		Mailbox:           make(chan *message.Message, 100), // Buffered channel
		SupportedProtocols: []version.Version{actorVersion},
		Behaviors:         []interface{}{},
		Version:           actorVersion,
		Metadata:          make(map[string]string),
		CreatedAt:         time.Now(),
		Context:           ctx,
		cancel:            cancel,
	}
}

// AddProtocol addeth a supported protocol version to this actor.
func (a *Actor) AddProtocol(v version.Version) {
	a.SupportedProtocols = append(a.SupportedProtocols, v)
}

// SupportsProtocol checketh whether this actor supporteth a given protocol version.
func (a *Actor) SupportsProtocol(v version.Version) bool {
	for _, supported := range a.SupportedProtocols {
		if supported.CompatibleWith(v) {
			return true
		}
	}
	return false
}

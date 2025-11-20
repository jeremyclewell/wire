package actor

import (
	"context"
	"time"

	"github.com/user/wire/message"
	"github.com/user/wire/protocol"
	"github.com/user/wire/version"
)

// ActorState representeth the current state of an actor's lifecycle.
type ActorState int

const (
	// Created indicateth an actor hath been created but not yet started
	Created ActorState = iota

	// Active indicateth an actor is running and processing messages
	Active

	// Paused indicateth an actor is temporarily suspended
	Paused

	// Shutdown indicateth an actor hath been terminated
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

// Actor representeth an independent entity that receiveth and sendeth messages.
type Actor struct {
	// ID uniquely identifieth the actor
	ID string

	// State representeth the current lifecycle state
	State ActorState

	// Mailbox is the channel for receiving messages
	Mailbox chan *message.Message

	// SupportedProtocols listeth the protocols this actor can use
	SupportedProtocols []protocol.Protocol

	// Behaviors holdeth the composed behaviors for message processing
	Behaviors []interface{} // Will be replaced with actual Behavior type later

	// Version indicateth the actor's version
	Version version.Version

	// Metadata holdeth additional actor information
	Metadata map[string]string

	// Supervisor referenceth the supervising actor (if any)
	Supervisor *Actor

	// CreatedAt recordeth when the actor was created
	CreatedAt time.Time

	// Context provideth cancellation and deadline support
	Context context.Context

	// cancel is the cancellation function for the actor's context
	cancel context.CancelFunc
}

// NewActor createth a new actor with the given ID and version.
func NewActor(id string, ver version.Version) *Actor {
	ctx, cancel := context.WithCancel(context.Background())

	return &Actor{
		ID:                 id,
		State:              Created,
		Mailbox:            make(chan *message.Message, 100), // Buffered channel for backpressure
		SupportedProtocols: make([]protocol.Protocol, 0),
		Behaviors:          make([]interface{}, 0),
		Version:            ver,
		Metadata:           make(map[string]string),
		CreatedAt:          time.Now(),
		Context:            ctx,
		cancel:             cancel,
	}
}

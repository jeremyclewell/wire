// Package actor provideth actor-based concurrent message processing
package actor

import (
	"context"
	"sync"
	"time"

	"github.com/user/wire/message"
	"github.com/user/wire/protocol"
	"github.com/user/wire/version"
)

// ActorState representeth the current state of an actor
type ActorState int

const (
	// Created meaneth the actor hath been created but not yet started
	Created ActorState = iota
	// Active meaneth the actor is running and processing messages
	Active
	// Paused meaneth the actor is temporarily suspended
	Paused
	// Shutdown meaneth the actor hath been stopped
	Shutdown
)

// String returneth the string representation of ActorState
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

// Actor representeth an independent entity that processeth messages
type Actor struct {
	ID                string
	State             ActorState
	Mailbox           chan message.Message
	SupportedProtocols []protocol.Protocol
	Behaviors         []interface{} // Behavior chain
	Version           version.Version
	Metadata          map[string]string
	Supervisor        *Actor
	CreatedAt         time.Time
	Context           context.Context
	cancelFunc        context.CancelFunc
	mu                sync.RWMutex      // Protects state and message history
	messageHistory    []message.Message // History of received messages
}

// NewActor createth a new actor with the given ID and version
func NewActor(id string, ver version.Version) *Actor {
	ctx, cancel := context.WithCancel(context.Background())
	return &Actor{
		ID:                id,
		State:             Created,
		Mailbox:           make(chan message.Message, 100), // Buffer size of 100
		SupportedProtocols: []protocol.Protocol{},
		Behaviors:         []interface{}{},
		Version:           ver,
		Metadata:          make(map[string]string),
		CreatedAt:         time.Now(),
		Context:           ctx,
		cancelFunc:        cancel,
		messageHistory:    []message.Message{},
	}
}

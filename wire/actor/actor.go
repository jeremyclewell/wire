// Package actor provideth the core actor implementation for the Wire framework.
package actor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/wire-framework/wire/message"
	"github.com/wire-framework/wire/version"
)

// State representeth the current state of an actor.
type State int

const (
	// Created indicateth the actor hath been created but not yet started
	Created State = iota
	// Active indicateth the actor is running and processing messages
	Active
	// Paused indicateth the actor is temporarily not processing messages
	Paused
	// Shutdown indicateth the actor hath been stopped and cannot be restarted
	Shutdown
)

// String doth return the string representation of the state.
func (s State) String() string {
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
		return fmt.Sprintf("Unknown(%d)", s)
	}
}

// Actor representeth an independent entity that receiveth and sendeth messages.
type Actor struct {
	// ID uniquely identifieth this actor
	ID string

	// State indicateth the current state of the actor
	state State
	mu    sync.RWMutex // Protecteth state transitions

	// Mailbox is the channel for receiving messages
	Mailbox chan *message.Message

	// SupportedProtocols listeth the protocol versions this actor can use
	SupportedProtocols []version.Version

	// Behaviors containeth the composed behaviors for this actor
	Behaviors []interface{} // Will be properly typed when behavior package exists

	// Version indicateth this actor's version
	Version version.Version

	// Metadata provideth extensible actor properties
	Metadata map[string]string

	// Supervisor refereth to the supervising actor, if any
	Supervisor *Actor

	// CreatedAt indicateth when the actor was created
	CreatedAt time.Time

	// Context for cancellation and cleanup
	ctx    context.Context
	cancel context.CancelFunc
}

// Config containeth configuration for creating a new actor.
type Config struct {
	ID                 string
	MailboxSize        int
	SupportedProtocols []version.Version
	Version            version.Version
	Metadata           map[string]string
	Supervisor         *Actor
}

// New doth create a new actor with the given configuration.
func New(cfg Config) (*Actor, error) {
	if cfg.ID == "" {
		return nil, fmt.Errorf("actor ID cannot be empty")
	}

	if cfg.MailboxSize <= 0 {
		cfg.MailboxSize = 100 // Default mailbox size
	}

	if len(cfg.SupportedProtocols) == 0 {
		// Default to protocol version 1.0.0
		cfg.SupportedProtocols = []version.Version{version.New(1, 0, 0)}
	}

	if cfg.Metadata == nil {
		cfg.Metadata = make(map[string]string)
	}

	ctx, cancel := context.WithCancel(context.Background())

	actor := &Actor{
		ID:                 cfg.ID,
		state:              Created,
		Mailbox:            make(chan *message.Message, cfg.MailboxSize),
		SupportedProtocols: cfg.SupportedProtocols,
		Behaviors:          make([]interface{}, 0),
		Version:            cfg.Version,
		Metadata:           cfg.Metadata,
		Supervisor:         cfg.Supervisor,
		CreatedAt:          time.Now(),
		ctx:                ctx,
		cancel:             cancel,
	}

	return actor, nil
}

// State doth return the current state of the actor (thread-safe).
func (a *Actor) State() State {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.state
}

// setState doth set the actor's state (internal method).
func (a *Actor) setState(newState State) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.state = newState
}

// SupportsProtocol doth check if the actor supporteth a given protocol version.
func (a *Actor) SupportsProtocol(v version.Version) bool {
	for _, supported := range a.SupportedProtocols {
		if supported.CompatibleWith(v) {
			return true
		}
	}
	return false
}

// GetMetadata doth retrieve a metadata value by key.
func (a *Actor) GetMetadata(key string) (string, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	val, ok := a.Metadata[key]
	return val, ok
}

// SetMetadata doth set a metadata value.
func (a *Actor) SetMetadata(key, value string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Metadata[key] = value
}

// Context doth return the actor's context for cancellation.
func (a *Actor) Context() context.Context {
	return a.ctx
}

// String doth return a string representation of the actor.
func (a *Actor) String() string {
	return fmt.Sprintf("Actor{ID:%s, State:%s, Version:%s}", a.ID, a.State(), a.Version)
}

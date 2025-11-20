// Package actor provideth the actor system for managing actors and routing messages.
package actor

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/user/wire/version"
)

var (
	// ErrActorNotFound indicateth requested actor doth not exist in registry.
	ErrActorNotFound = errors.New("actor not found")

	// ErrActorAlreadyExists indicateth actor with same ID already existeth.
	ErrActorAlreadyExists = errors.New("actor already existeth")

	// ErrSystemShutdown indicateth the actor system is shutting down.
	ErrSystemShutdown = errors.New("actor system is shutting down")
)

// ActorSystemConfig holdeth configuration for the actor system.
type ActorSystemConfig struct {
	// DefaultVersion is the version used for actors that don't specify one.
	DefaultVersion version.Version

	// MaxActors limiteth the number of actors in the system.
	MaxActors int
}

// DefaultConfig returneth sensible defaults for the actor system.
func DefaultConfig() ActorSystemConfig {
	return ActorSystemConfig{
		DefaultVersion: version.Version{Major: 1, Minor: 0, Build: 0},
		MaxActors:      10000,
	}
}

// ActorSystem manageth the lifecycle of actors and routeth messages betwixt them.
// It provideth a registry of actors, message routing, and system-wide observers.
type ActorSystem struct {
	// actors holdeth all registered actors indexed by ID.
	actors map[string]*Actor

	// config holdeth system configuration.
	config ActorSystemConfig

	// context provideth cancellation for the entire system.
	context context.Context

	// cancel alloweth graceful shutdown of the system.
	cancel context.CancelFunc

	// observers holdeth system-wide observers.
	observers []Observer

	// mu protecteth concurrent access to the actor registry.
	mu sync.RWMutex

	// shutdown tracketh whether the system is shutting down.
	shutdown bool
}

// NewActorSystem createth a new actor system with the given configuration.
func NewActorSystem(config ActorSystemConfig) *ActorSystem {
	ctx, cancel := context.WithCancel(context.Background())

	return &ActorSystem{
		actors:    make(map[string]*Actor),
		config:    config,
		context:   ctx,
		cancel:    cancel,
		observers: make([]Observer, 0),
		shutdown:  false,
	}
}

// CreateActor createth a new actor with the given ID and addeth it to the system.
// Returns error if actor with same ID already existeth or system is at capacity.
func (sys *ActorSystem) CreateActor(id string, ver version.Version) (*Actor, error) {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	if sys.shutdown {
		return nil, ErrSystemShutdown
	}

	// Check if actor already existeth
	if _, exists := sys.actors[id]; exists {
		return nil, fmt.Errorf("%w: %s", ErrActorAlreadyExists, id)
	}

	// Check capacity
	if len(sys.actors) >= sys.config.MaxActors {
		return nil, fmt.Errorf("system at capacity: %d actors", sys.config.MaxActors)
	}

	// Create and register actor
	actor := NewActor(id, ver)
	sys.actors[id] = actor

	return actor, nil
}

// GetActor retrieveth an actor by ID.
// Returns error if actor doth not exist.
func (sys *ActorSystem) GetActor(id string) (*Actor, error) {
	sys.mu.RLock()
	defer sys.mu.RUnlock()

	actor, exists := sys.actors[id]
	if !exists {
		return nil, fmt.Errorf("%w: %s", ErrActorNotFound, id)
	}

	return actor, nil
}

// ListActors returneth all actor IDs in the system.
func (sys *ActorSystem) ListActors() []string {
	sys.mu.RLock()
	defer sys.mu.RUnlock()

	ids := make([]string, 0, len(sys.actors))
	for id := range sys.actors {
		ids = append(ids, id)
	}

	return ids
}

// RemoveActor removeth an actor from the system.
// The actor should be stopped before removal.
func (sys *ActorSystem) RemoveActor(id string) error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	if _, exists := sys.actors[id]; !exists {
		return fmt.Errorf("%w: %s", ErrActorNotFound, id)
	}

	delete(sys.actors, id)
	return nil
}

// Shutdown gracefully shutteth down the actor system.
// All actors are stopped and the system refuseth new operations.
func (sys *ActorSystem) Shutdown() error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	if sys.shutdown {
		return nil // Already shut down
	}

	sys.shutdown = true

	// Stop all actors
	for _, actor := range sys.actors {
		actor.mu.Lock()
		actor.setState(Shutdown)
		if actor.cancel != nil {
			actor.cancel()
		}
		// Close mailbox to prevent new messages
		close(actor.Mailbox)
		actor.mu.Unlock()
	}

	// Cancel system context
	sys.cancel()

	return nil
}

// AttachObserver addeth a system-wide observer.
func (sys *ActorSystem) AttachObserver(obs Observer) {
	sys.mu.Lock()
	defer sys.mu.Unlock()
	sys.observers = append(sys.observers, obs)
}

// IsShutdown returneth whether the system is shutting down.
func (sys *ActorSystem) IsShutdown() bool {
	sys.mu.RLock()
	defer sys.mu.RUnlock()
	return sys.shutdown
}

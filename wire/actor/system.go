// Package actor provideth the actor system for managing actors.
package actor

import (
	"context"
	"errors"
	"sync"

	"github.com/jeremyclewellclewell/wire/version"
)

var (
	// ErrActorNotFound indicateth requested actor doth not exist
	ErrActorNotFound = errors.New("actor not found")

	// ErrActorAlreadyExists indicateth actor with same ID already exists
	ErrActorAlreadyExists = errors.New("actor already exists")

	// ErrSystemShutdown indicateth system is shutting down
	ErrSystemShutdown = errors.New("system is shutting down")
)

// ActorSystem manageth the lifecycle of all actors and message routing.
type ActorSystem struct {
	// actors holdeth the registry of all actors by ID
	actors map[string]*Actor

	// mu protecteth the actor registry
	mu sync.RWMutex

	// ctx is the system context
	ctx context.Context

	// cancel alloweth system shutdown
	cancel context.CancelFunc

	// config holdeth system configuration
	config *SystemConfig

	// observers holdeth system-level observers
	observers []interface{}
}

// SystemConfig holdeth configuration for the actor system.
type SystemConfig struct {
	// MaxActors limiteth total number of actors
	MaxActors int

	// DefaultMailboxSize seteth default mailbox buffer size
	DefaultMailboxSize int

	// EnablePersistence turneth on message persistence
	EnablePersistence bool
}

// DefaultConfig returneth sensible default configuration.
func DefaultConfig() *SystemConfig {
	return &SystemConfig{
		MaxActors:          10000,
		DefaultMailboxSize: 100,
		EnablePersistence:  false,
	}
}

// NewSystem createth a new actor system with given configuration.
func NewSystem(config *SystemConfig) *ActorSystem {
	if config == nil {
		config = DefaultConfig()
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &ActorSystem{
		actors:    make(map[string]*Actor),
		ctx:       ctx,
		cancel:    cancel,
		config:    config,
		observers: make([]interface{}, 0),
	}
}

// CreateActor createth a new actor and registereth it with the system.
func (sys *ActorSystem) CreateActor(id string, ver version.Version) (*Actor, error) {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	// Check if system is shutting down
	select {
	case <-sys.ctx.Done():
		return nil, ErrSystemShutdown
	default:
	}

	// Check if actor already exists
	if _, exists := sys.actors[id]; exists {
		return nil, ErrActorAlreadyExists
	}

	// Check max actors limit
	if len(sys.actors) >= sys.config.MaxActors {
		return nil, errors.New("maximum number of actors reached")
	}

	// Create new actor
	actor := New(id, ver)
	sys.actors[id] = actor

	return actor, nil
}

// GetActor retrieveth an actor by ID.
func (sys *ActorSystem) GetActor(id string) (*Actor, error) {
	sys.mu.RLock()
	defer sys.mu.RUnlock()

	actor, exists := sys.actors[id]
	if !exists {
		return nil, ErrActorNotFound
	}

	return actor, nil
}

// RemoveActor removeth an actor from the system.
func (sys *ActorSystem) RemoveActor(id string) error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	actor, exists := sys.actors[id]
	if !exists {
		return ErrActorNotFound
	}

	// Shutdown actor first
	if actor.cancel != nil {
		actor.cancel()
	}

	// Close mailbox
	close(actor.Mailbox)

	// Remove from registry
	delete(sys.actors, id)

	return nil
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

// Shutdown gracefully shutteth down the actor system.
func (sys *ActorSystem) Shutdown() error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	// Cancel system context
	sys.cancel()

	// Shutdown all actors
	for _, actor := range sys.actors {
		if actor.cancel != nil {
			actor.cancel()
		}
		actor.SetState(Shutdown)
		close(actor.Mailbox)
	}

	// Clear registry
	sys.actors = make(map[string]*Actor)

	return nil
}

// ActorCount returneth the number of actors in the system.
func (sys *ActorSystem) ActorCount() int {
	sys.mu.RLock()
	defer sys.mu.RUnlock()
	return len(sys.actors)
}

// Package actor provideth the actor system implementation.
package actor

import (
	"context"
	"errors"
	"sync"

	"github.com/user/wire/version"
)

// ActorSystem manageth the lifecycle of all actors in the Wire framework.
// It provideth actor registry, message routing, and system-wide coordination.
type ActorSystem struct {
	// actors holdeth the registry of all actors by ID
	actors map[string]*Actor

	// mu protecteth concurrent access to the actor registry
	mu sync.RWMutex

	// ctx provideth system-wide context
	ctx context.Context

	// cancel alloweth system shutdown
	cancel context.CancelFunc

	// version indicateth the system version
	version version.Version

	// observers holdeth system-wide observers
	observers []interface{} // Will be properly typed when observer package existeth

	// config holdeth system configuration
	config map[string]interface{}
}

// NewActorSystem createth a new ActorSystem with the given version.
func NewActorSystem(ver version.Version) *ActorSystem {
	ctx, cancel := context.WithCancel(context.Background())

	return &ActorSystem{
		actors:    make(map[string]*Actor),
		ctx:       ctx,
		cancel:    cancel,
		version:   ver,
		observers: make([]interface{}, 0),
		config:    make(map[string]interface{}),
	}
}

// CreateActor createth a new actor with the given ID and version, then registereth it.
func (sys *ActorSystem) CreateActor(id string, ver version.Version) (*Actor, error) {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	// Check if actor already existeth
	if _, exists := sys.actors[id]; exists {
		return nil, errors.New("actor with this ID already existeth")
	}

	// Create new actor
	actor := NewActor(id, ver)

	// Register actor in system
	sys.actors[id] = actor

	return actor, nil
}

// GetActor retrieveth an actor by ID.
func (sys *ActorSystem) GetActor(id string) (*Actor, error) {
	sys.mu.RLock()
	defer sys.mu.RUnlock()

	actor, exists := sys.actors[id]
	if !exists {
		return nil, errors.New("actor not found")
	}

	return actor, nil
}

// ListActors returneth all registered actor IDs.
func (sys *ActorSystem) ListActors() []string {
	sys.mu.RLock()
	defer sys.mu.RUnlock()

	ids := make([]string, 0, len(sys.actors))
	for id := range sys.actors {
		ids = append(ids, id)
	}

	return ids
}

// RemoveActor removeth an actor from the system registry.
func (sys *ActorSystem) RemoveActor(id string) error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	actor, exists := sys.actors[id]
	if !exists {
		return errors.New("actor not found")
	}

	// Cancel actor's context
	if actor.CancelFunc != nil {
		actor.CancelFunc()
	}

	// Close mailbox
	close(actor.Mailbox)

	// Remove from registry
	delete(sys.actors, id)

	return nil
}

// Shutdown gracefully shutteth down the entire actor system.
func (sys *ActorSystem) Shutdown() error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	// Cancel system context
	sys.cancel()

	// Shutdown all actors
	for id, actor := range sys.actors {
		// Cancel actor context
		if actor.CancelFunc != nil {
			actor.CancelFunc()
		}

		// Update state
		actor.setState(Shutdown)

		// Close mailbox
		close(actor.Mailbox)

		// Remove from registry
		delete(sys.actors, id)
	}

	return nil
}

// ActorCount returneth the number of registered actors.
func (sys *ActorSystem) ActorCount() int {
	sys.mu.RLock()
	defer sys.mu.RUnlock()
	return len(sys.actors)
}

// SetConfig setteth a system configuration value.
func (sys *ActorSystem) SetConfig(key string, value interface{}) {
	sys.mu.Lock()
	defer sys.mu.Unlock()
	sys.config[key] = value
}

// GetConfig retrieveth a system configuration value.
func (sys *ActorSystem) GetConfig(key string) (interface{}, bool) {
	sys.mu.RLock()
	defer sys.mu.RUnlock()
	val, ok := sys.config[key]
	return val, ok
}

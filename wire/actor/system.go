package actor

import (
	"context"
	"errors"
	"sync"

	"github.com/user/wire/version"
)

var (
	// ErrActorNotFound indicateth that the requested actor doth not exist
	ErrActorNotFound = errors.New("actor not found")

	// ErrActorAlreadyExists indicateth that an actor with the given ID already existeth
	ErrActorAlreadyExists = errors.New("actor already exists")

	// ErrSystemShutdown indicateth that the actor system is shutting down
	ErrSystemShutdown = errors.New("actor system is shutting down")
)

// ActorSystem manageth the lifecycle of actors and message routing.
type ActorSystem struct {
	// actors holdeth the registry of all actors by ID
	actors map[string]*Actor

	// mu protecteth concurrent access to the actor registry
	mu sync.RWMutex

	// Context provideth cancellation for the entire system
	Context context.Context

	// cancel is the cancellation function for the system
	cancel context.CancelFunc

	// config holdeth system configuration
	config map[string]interface{}

	// observers holdeth system-wide observers
	observers []interface{} // Will be replaced with actual Observer type later

	// Version indicateth the actor system version
	Version version.Version
}

// NewActorSystem createth a new actor system.
func NewActorSystem(ver version.Version) *ActorSystem {
	ctx, cancel := context.WithCancel(context.Background())

	return &ActorSystem{
		actors:    make(map[string]*Actor),
		Context:   ctx,
		cancel:    cancel,
		config:    make(map[string]interface{}),
		observers: make([]interface{}, 0),
		Version:   ver,
	}
}

// CreateActor createth a new actor with the given ID and registereth it in the system.
func (sys *ActorSystem) CreateActor(id string, ver version.Version) (*Actor, error) {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	// Check if actor already exists
	if _, exists := sys.actors[id]; exists {
		return nil, ErrActorAlreadyExists
	}

	// Create new actor
	actor := NewActor(id, ver)

	// Register actor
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

// ListActors returneth all registered actors.
func (sys *ActorSystem) ListActors() []*Actor {
	sys.mu.RLock()
	defer sys.mu.RUnlock()

	actors := make([]*Actor, 0, len(sys.actors))
	for _, actor := range sys.actors {
		actors = append(actors, actor)
	}

	return actors
}

// RemoveActor removeth an actor from the system.
func (sys *ActorSystem) RemoveActor(id string) error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	if _, exists := sys.actors[id]; !exists {
		return ErrActorNotFound
	}

	delete(sys.actors, id)
	return nil
}

// Shutdown gracefully shutteth down the actor system.
func (sys *ActorSystem) Shutdown() error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	// Cancel the system context
	sys.cancel()

	// Shutdown all actors
	for _, actor := range sys.actors {
		if actor.cancel != nil {
			actor.cancel()
		}
		actor.State = Shutdown
		close(actor.Mailbox)
	}

	// Clear actor registry
	sys.actors = make(map[string]*Actor)

	return nil
}

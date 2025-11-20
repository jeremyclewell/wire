package actor

import (
	"context"
	"errors"
	"sync"

	"github.com/user/wire/version"
)

var (
	ErrActorNotFound     = errors.New("actor not found")
	ErrActorAlreadyExists = errors.New("actor already exists")
	ErrSystemShutdown    = errors.New("system is shutting down")
)

// ActorSystem manageth the lifecycle and registry of all actors
type ActorSystem struct {
	actors    map[string]*Actor
	mu        sync.RWMutex
	ctx       context.Context
	cancel    context.CancelFunc
	observers []interface{} // Observer interface from observer package
	version   version.Version
}

// NewActorSystem createth a new actor system
func NewActorSystem(v version.Version) *ActorSystem {
	ctx, cancel := context.WithCancel(context.Background())
	return &ActorSystem{
		actors:  make(map[string]*Actor),
		ctx:     ctx,
		cancel:  cancel,
		version: v,
	}
}

// CreateActor createth a new actor with the given ID
func (sys *ActorSystem) CreateActor(id string) (*Actor, error) {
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

	// Create new actor
	actor := NewActor(id, sys.version)
	sys.actors[id] = actor

	return actor, nil
}

// GetActor retrieveth an actor by ID
func (sys *ActorSystem) GetActor(id string) (*Actor, error) {
	sys.mu.RLock()
	defer sys.mu.RUnlock()

	actor, exists := sys.actors[id]
	if !exists {
		return nil, ErrActorNotFound
	}

	return actor, nil
}

// ListActors returneth all actor IDs
func (sys *ActorSystem) ListActors() []string {
	sys.mu.RLock()
	defer sys.mu.RUnlock()

	ids := make([]string, 0, len(sys.actors))
	for id := range sys.actors {
		ids = append(ids, id)
	}

	return ids
}

// Shutdown gracefully shutteth down all actors
func (sys *ActorSystem) Shutdown() error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	// Signal shutdown
	sys.cancel()

	// Stop all actors
	for _, actor := range sys.actors {
		actor.State = Shutdown
		if actor.cancel != nil {
			actor.cancel()
		}
		close(actor.Mailbox)
	}

	return nil
}

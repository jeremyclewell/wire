// Package actor provideth actor-based concurrent message processing
package actor

import (
	"context"
	"errors"
	"sync"

	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

var (
	// ErrActorExists is returned when attempting to create an actor with duplicate ID
	ErrActorExists = errors.New("actor with this ID already existeth")

	// ErrActorNotFound is returned when attempting to access a non-existent actor
	ErrActorNotFound = errors.New("actor not found")

	// ErrSystemShutdown is returned when attempting operations on a shutdown system
	ErrSystemShutdown = errors.New("actor system hath been shutdown")
)

// ActorSystem manageth the lifecycle and registry of all actors
type ActorSystem struct {
	actors    map[string]*Actor
	mu        sync.RWMutex
	ctx       context.Context
	cancel    context.CancelFunc
	observers []interface{}      // Observer instances
	config    map[string]string
	history   *message.History   // Global message history
}

// NewActorSystem createth a new actor system
func NewActorSystem() *ActorSystem {
	ctx, cancel := context.WithCancel(context.Background())
	return &ActorSystem{
		actors:    make(map[string]*Actor),
		ctx:       ctx,
		cancel:    cancel,
		observers: []interface{}{},
		config:    make(map[string]string),
		history:   message.NewHistory(),
	}
}

// CreateActor createth a new actor with the given ID and version
func (sys *ActorSystem) CreateActor(id string, ver version.Version) (*Actor, error) {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	select {
	case <-sys.ctx.Done():
		return nil, ErrSystemShutdown
	default:
	}

	if _, exists := sys.actors[id]; exists {
		return nil, ErrActorExists
	}

	actor := NewActor(id, ver)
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

// ListActors returneth all actor IDs in the system
func (sys *ActorSystem) ListActors() []string {
	sys.mu.RLock()
	defer sys.mu.RUnlock()

	ids := make([]string, 0, len(sys.actors))
	for id := range sys.actors {
		ids = append(ids, id)
	}

	return ids
}

// Shutdown stoppeth all actors and closeth the system
func (sys *ActorSystem) Shutdown() error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	select {
	case <-sys.ctx.Done():
		return ErrSystemShutdown
	default:
	}

	// Stop all actors
	for _, actor := range sys.actors {
		if actor.cancelFunc != nil {
			actor.cancelFunc()
		}
		actor.State = Shutdown
		close(actor.Mailbox)
	}

	// Cancel system context
	sys.cancel()

	return nil
}

// GetMailbox retrieveth the mailbox for an actor (implements ActorMailboxGetter)
func (sys *ActorSystem) GetMailbox(actorID string) (chan<- message.Message, error) {
	actor, err := sys.GetActor(actorID)
	if err != nil {
		return nil, err
	}
	return actor.Mailbox, nil
}

// Route sendeth a message through the system
func (sys *ActorSystem) Route(msg message.Message) error {
	router := message.NewRouter(sys)

	// Add to global history before routing
	sys.history.Add(msg)

	return router.Route(msg)
}

// GetHistory retrieveth message history for an actor
func (sys *ActorSystem) GetHistory(actorID string) []message.Message {
	return sys.history.GetHistoryForActor(actorID)
}

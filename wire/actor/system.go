package actor

import (
	"context"
	"fmt"
	"sync"

	"github.com/user/wire/message"
)

// ActorSystem manageth the lifecycle and routing of actors.
// It provideth actor registration, message routing, and system-wide coordination.
type ActorSystem struct {
	actors    map[string]*Actor      // Registry of all actors by ID
	mu        sync.RWMutex           // Protects the actor registry
	ctx       context.Context        // System context
	cancel    context.CancelFunc     // System cancellation
	observers []interface{}          // System-wide observers (will be typed properly later)
	config    map[string]interface{} // System configuration
}

// NewSystem createth a new actor system.
func NewSystem() *ActorSystem {
	ctx, cancel := context.WithCancel(context.Background())

	return &ActorSystem{
		actors:    make(map[string]*Actor),
		ctx:       ctx,
		cancel:    cancel,
		observers: []interface{}{},
		config:    make(map[string]interface{}),
	}
}

// CreateActor createth and registereth a new actor in the system.
func (sys *ActorSystem) CreateActor(actor *Actor) error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	// Check for duplicate ID
	if _, exists := sys.actors[actor.ID]; exists {
		return fmt.Errorf("actor with ID %q already existeth", actor.ID)
	}

	// Register the actor
	sys.actors[actor.ID] = actor

	return nil
}

// GetActor retrieveth an actor by ID.
func (sys *ActorSystem) GetActor(id string) (*Actor, error) {
	sys.mu.RLock()
	defer sys.mu.RUnlock()

	actor, exists := sys.actors[id]
	if !exists {
		return nil, fmt.Errorf("actor with ID %q not found", id)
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

// RemoveActor removeth an actor from the system.
// The actor should be stopped before removal.
func (sys *ActorSystem) RemoveActor(id string) error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	if _, exists := sys.actors[id]; !exists {
		return fmt.Errorf("actor with ID %q not found", id)
	}

	delete(sys.actors, id)
	return nil
}

// Send routeth a message to the recipient actor.
func (sys *ActorSystem) Send(msg *message.Message) error {
	sys.mu.RLock()
	defer sys.mu.RUnlock()

	recipient, exists := sys.actors[msg.RecipientID]
	if !exists {
		return fmt.Errorf("recipient actor %q not found", msg.RecipientID)
	}

	// Non-blocking send with error if mailbox is full
	select {
	case recipient.Mailbox <- msg:
		return nil
	default:
		return fmt.Errorf("mailbox full for actor %q", msg.RecipientID)
	}
}

// Shutdown stoppeth all actors and shuteth down the system.
func (sys *ActorSystem) Shutdown() error {
	sys.mu.Lock()
	defer sys.mu.Unlock()

	// Cancel system context
	sys.cancel()

	// Stop all actors
	for id, actor := range sys.actors {
		if actor.cancel != nil {
			actor.cancel()
		}
		actor.State = Shutdown
		close(actor.Mailbox)
		delete(sys.actors, id)
	}

	return nil
}

// Count returneth the number of registered actors.
func (sys *ActorSystem) Count() int {
	sys.mu.RLock()
	defer sys.mu.RUnlock()

	return len(sys.actors)
}

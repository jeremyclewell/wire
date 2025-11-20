// Package actor provideth actor system management for the Wire framework.
package actor

import (
	"context"
	"fmt"
	"sync"

	"github.com/wire-framework/wire/version"
)

// System representeth an actor system that manageth the lifecycle of actors.
type System struct {
	// actors is the registry of all actors by ID
	actors map[string]*Actor
	mu     sync.RWMutex

	// config containeth system-wide configuration
	config SystemConfig

	// ctx is the system-wide context for shutdown coordination
	ctx    context.Context
	cancel context.CancelFunc

	// observers will be added when observer package is implemented
	observers []interface{}
}

// SystemConfig containeth configuration for the actor system.
type SystemConfig struct {
	// Name identifieth this actor system
	Name string

	// DefaultProtocol is the default protocol version for actors
	DefaultProtocol version.Version

	// MaxActors limiteth the number of actors (0 = unlimited)
	MaxActors int
}

// NewSystem doth create a new actor system with the given configuration.
func NewSystem(config SystemConfig) (*System, error) {
	if config.Name == "" {
		return nil, fmt.Errorf("system name cannot be empty")
	}

	// Set default protocol if not specified
	if config.DefaultProtocol.Major == 0 && config.DefaultProtocol.Minor == 0 && config.DefaultProtocol.Build == 0 {
		config.DefaultProtocol = version.New(1, 0, 0)
	}

	ctx, cancel := context.WithCancel(context.Background())

	system := &System{
		actors:    make(map[string]*Actor),
		config:    config,
		ctx:       ctx,
		cancel:    cancel,
		observers: make([]interface{}, 0),
	}

	return system, nil
}

// CreateActor doth create a new actor and registereth it in the system.
func (s *System) CreateActor(cfg Config) (*Actor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if actor already exists
	if _, exists := s.actors[cfg.ID]; exists {
		return nil, fmt.Errorf("actor with ID %q already exists", cfg.ID)
	}

	// Check max actors limit
	if s.config.MaxActors > 0 && len(s.actors) >= s.config.MaxActors {
		return nil, fmt.Errorf("maximum number of actors (%d) reached", s.config.MaxActors)
	}

	// Set default version if not specified
	if cfg.Version.Major == 0 && cfg.Version.Minor == 0 && cfg.Version.Build == 0 {
		cfg.Version = s.config.DefaultProtocol
	}

	// Create the actor
	actor, err := New(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create actor: %w", err)
	}

	// Register the actor
	s.actors[cfg.ID] = actor

	return actor, nil
}

// GetActor doth retrieve an actor by ID.
func (s *System) GetActor(id string) (*Actor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	actor, exists := s.actors[id]
	if !exists {
		return nil, fmt.Errorf("actor with ID %q not found", id)
	}

	return actor, nil
}

// ListActors doth return all registered actors.
func (s *System) ListActors() []*Actor {
	s.mu.RLock()
	defer s.mu.RUnlock()

	actors := make([]*Actor, 0, len(s.actors))
	for _, actor := range s.actors {
		actors = append(actors, actor)
	}

	return actors
}

// RemoveActor doth remove an actor from the system.
func (s *System) RemoveActor(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	actor, exists := s.actors[id]
	if !exists {
		return fmt.Errorf("actor with ID %q not found", id)
	}

	// Cancel the actor's context
	actor.cancel()

	// Remove from registry
	delete(s.actors, id)

	return nil
}

// ActorCount doth return the number of registered actors.
func (s *System) ActorCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.actors)
}

// Shutdown doth gracefully shut down the actor system.
// It stopeth all actors and cleaneth up resources.
func (s *System) Shutdown() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Cancel system context
	s.cancel()

	// Shutdown all actors
	for id, actor := range s.actors {
		actor.setState(Shutdown)
		actor.cancel()
		close(actor.Mailbox)
		delete(s.actors, id)
	}

	return nil
}

// Context doth return the system's context for cancellation.
func (s *System) Context() context.Context {
	return s.ctx
}

// Config doth return the system configuration.
func (s *System) Config() SystemConfig {
	return s.config
}

// String doth return a string representation of the system.
func (s *System) String() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return fmt.Sprintf("System{Name:%s, Actors:%d}", s.config.Name, len(s.actors))
}

package actor

import (
	"testing"

	"github.com/user/wire/version"
)

func TestNewActorSystem(t *testing.T) {
	ver := version.NewVersion(1, 0, 0)
	sys := NewActorSystem(ver)

	if sys == nil {
		t.Fatal("NewActorSystem returned nil")
	}

	if sys.actors == nil {
		t.Error("actors map should be initialized")
	}

	if sys.Context == nil {
		t.Error("context should be initialized")
	}

	if sys.Version != ver {
		t.Errorf("expected version %v, got %v", ver, sys.Version)
	}
}

func TestCreateActor(t *testing.T) {
	sys := NewActorSystem(version.NewVersion(1, 0, 0))
	actorVer := version.NewVersion(1, 0, 0)

	// Test creating a new actor
	actor, err := sys.CreateActor("test-actor", actorVer)
	if err != nil {
		t.Fatalf("unexpected error creating actor: %v", err)
	}

	if actor == nil {
		t.Fatal("CreateActor returned nil")
	}

	if actor.ID != "test-actor" {
		t.Errorf("expected actor ID 'test-actor', got %v", actor.ID)
	}

	// Test creating duplicate actor
	_, err = sys.CreateActor("test-actor", actorVer)
	if err != ErrActorAlreadyExists {
		t.Errorf("expected ErrActorAlreadyExists, got %v", err)
	}
}

func TestGetActor(t *testing.T) {
	sys := NewActorSystem(version.NewVersion(1, 0, 0))
	actorVer := version.NewVersion(1, 0, 0)

	// Test getting non-existent actor
	_, err := sys.GetActor("non-existent")
	if err != ErrActorNotFound {
		t.Errorf("expected ErrActorNotFound, got %v", err)
	}

	// Create an actor
	created, err := sys.CreateActor("test-actor", actorVer)
	if err != nil {
		t.Fatalf("unexpected error creating actor: %v", err)
	}

	// Test getting existing actor
	retrieved, err := sys.GetActor("test-actor")
	if err != nil {
		t.Errorf("unexpected error getting actor: %v", err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("expected retrieved actor to match created actor")
	}
}

func TestListActors(t *testing.T) {
	sys := NewActorSystem(version.NewVersion(1, 0, 0))
	actorVer := version.NewVersion(1, 0, 0)

	// Test empty list
	actors := sys.ListActors()
	if len(actors) != 0 {
		t.Errorf("expected empty list, got %d actors", len(actors))
	}

	// Create multiple actors
	sys.CreateActor("actor1", actorVer)
	sys.CreateActor("actor2", actorVer)
	sys.CreateActor("actor3", actorVer)

	// Test list with actors
	actors = sys.ListActors()
	if len(actors) != 3 {
		t.Errorf("expected 3 actors, got %d", len(actors))
	}
}

func TestRemoveActor(t *testing.T) {
	sys := NewActorSystem(version.NewVersion(1, 0, 0))
	actorVer := version.NewVersion(1, 0, 0)

	// Test removing non-existent actor
	err := sys.RemoveActor("non-existent")
	if err != ErrActorNotFound {
		t.Errorf("expected ErrActorNotFound, got %v", err)
	}

	// Create an actor
	sys.CreateActor("test-actor", actorVer)

	// Test removing existing actor
	err = sys.RemoveActor("test-actor")
	if err != nil {
		t.Errorf("unexpected error removing actor: %v", err)
	}

	// Verify actor is removed
	_, err = sys.GetActor("test-actor")
	if err != ErrActorNotFound {
		t.Error("actor should be removed")
	}
}

func TestShutdown(t *testing.T) {
	sys := NewActorSystem(version.NewVersion(1, 0, 0))
	actorVer := version.NewVersion(1, 0, 0)

	// Create multiple actors
	sys.CreateActor("actor1", actorVer)
	sys.CreateActor("actor2", actorVer)

	// Shutdown the system
	err := sys.Shutdown()
	if err != nil {
		t.Errorf("unexpected error during shutdown: %v", err)
	}

	// Verify all actors are removed
	actors := sys.ListActors()
	if len(actors) != 0 {
		t.Errorf("expected all actors to be removed, got %d", len(actors))
	}

	// Verify context is cancelled
	select {
	case <-sys.Context.Done():
		// Expected: context should be cancelled
	default:
		t.Error("system context should be cancelled after shutdown")
	}
}

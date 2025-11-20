package actor

import (
	"testing"

	"github.com/user/wire/version"
)

func TestNewActorSystem(t *testing.T) {
	sys := NewActorSystem()

	if sys == nil {
		t.Fatal("NewActorSystem() returned nil")
	}

	if sys.actors == nil {
		t.Error("ActorSystem.actors should not be nil")
	}

	if sys.ctx == nil {
		t.Error("ActorSystem.ctx should not be nil")
	}

	if sys.observers == nil {
		t.Error("ActorSystem.observers should not be nil")
	}

	if sys.config == nil {
		t.Error("ActorSystem.config should not be nil")
	}
}

func TestCreateActor(t *testing.T) {
	sys := NewActorSystem()
	ver := version.Version{Major: 1, Minor: 0, Build: 0}

	actor, err := sys.CreateActor("actor-1", ver)
	if err != nil {
		t.Fatalf("CreateActor() error = %v", err)
	}

	if actor == nil {
		t.Fatal("CreateActor() returned nil actor")
	}

	if actor.ID != "actor-1" {
		t.Errorf("Actor.ID = %v, want actor-1", actor.ID)
	}

	if actor.State != Created {
		t.Errorf("Actor.State = %v, want Created", actor.State)
	}
}

func TestCreateActorDuplicate(t *testing.T) {
	sys := NewActorSystem()
	ver := version.Version{Major: 1, Minor: 0, Build: 0}

	_, err := sys.CreateActor("actor-1", ver)
	if err != nil {
		t.Fatalf("First CreateActor() error = %v", err)
	}

	_, err = sys.CreateActor("actor-1", ver)
	if err != ErrActorExists {
		t.Errorf("Second CreateActor() error = %v, want ErrActorExists", err)
	}
}

func TestGetActor(t *testing.T) {
	sys := NewActorSystem()
	ver := version.Version{Major: 1, Minor: 0, Build: 0}

	created, err := sys.CreateActor("actor-1", ver)
	if err != nil {
		t.Fatalf("CreateActor() error = %v", err)
	}

	retrieved, err := sys.GetActor("actor-1")
	if err != nil {
		t.Fatalf("GetActor() error = %v", err)
	}

	if retrieved != created {
		t.Error("GetActor() returned different actor instance")
	}
}

func TestGetActorNotFound(t *testing.T) {
	sys := NewActorSystem()

	_, err := sys.GetActor("nonexistent")
	if err != ErrActorNotFound {
		t.Errorf("GetActor() error = %v, want ErrActorNotFound", err)
	}
}

func TestListActors(t *testing.T) {
	sys := NewActorSystem()
	ver := version.Version{Major: 1, Minor: 0, Build: 0}

	// Empty system
	ids := sys.ListActors()
	if len(ids) != 0 {
		t.Errorf("ListActors() returned %v actors, want 0", len(ids))
	}

	// Create actors
	sys.CreateActor("actor-1", ver)
	sys.CreateActor("actor-2", ver)
	sys.CreateActor("actor-3", ver)

	ids = sys.ListActors()
	if len(ids) != 3 {
		t.Errorf("ListActors() returned %v actors, want 3", len(ids))
	}
}

func TestShutdown(t *testing.T) {
	sys := NewActorSystem()
	ver := version.Version{Major: 1, Minor: 0, Build: 0}

	actor, _ := sys.CreateActor("actor-1", ver)

	err := sys.Shutdown()
	if err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}

	if actor.State != Shutdown {
		t.Errorf("Actor.State = %v, want Shutdown", actor.State)
	}

	// Attempting operations after shutdown should fail
	_, err = sys.CreateActor("actor-2", ver)
	if err != ErrSystemShutdown {
		t.Errorf("CreateActor() after shutdown error = %v, want ErrSystemShutdown", err)
	}

	// Second shutdown should return error
	err = sys.Shutdown()
	if err != ErrSystemShutdown {
		t.Errorf("Second Shutdown() error = %v, want ErrSystemShutdown", err)
	}
}

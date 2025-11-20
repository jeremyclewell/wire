package actor

import (
	"testing"

	"github.com/user/wire/version"
)

func TestNewActorSystem(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	sys := NewActorSystem(v)

	if sys == nil {
		t.Fatal("NewActorSystem() returned nil")
	}

	if sys.actors == nil {
		t.Error("NewActorSystem() did not initialize actors map")
	}

	if sys.ctx == nil {
		t.Error("NewActorSystem() did not create context")
	}
}

func TestCreateActor(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	sys := NewActorSystem(v)

	// Create first actor
	actor, err := sys.CreateActor("actor1")
	if err != nil {
		t.Fatalf("CreateActor() error = %v", err)
	}

	if actor.ID != "actor1" {
		t.Errorf("CreateActor() ID = %v, want actor1", actor.ID)
	}

	// Try to create duplicate actor
	_, err = sys.CreateActor("actor1")
	if err != ErrActorAlreadyExists {
		t.Errorf("CreateActor() duplicate error = %v, want %v", err, ErrActorAlreadyExists)
	}
}

func TestGetActor(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	sys := NewActorSystem(v)

	// Create actor
	created, _ := sys.CreateActor("actor1")

	// Get existing actor
	actor, err := sys.GetActor("actor1")
	if err != nil {
		t.Fatalf("GetActor() error = %v", err)
	}

	if actor.ID != created.ID {
		t.Errorf("GetActor() returned different actor")
	}

	// Get non-existent actor
	_, err = sys.GetActor("nonexistent")
	if err != ErrActorNotFound {
		t.Errorf("GetActor() error = %v, want %v", err, ErrActorNotFound)
	}
}

func TestListActors(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	sys := NewActorSystem(v)

	// Initially empty
	list := sys.ListActors()
	if len(list) != 0 {
		t.Errorf("ListActors() initially returned %d actors, want 0", len(list))
	}

	// Create actors
	sys.CreateActor("actor1")
	sys.CreateActor("actor2")

	list = sys.ListActors()
	if len(list) != 2 {
		t.Errorf("ListActors() returned %d actors, want 2", len(list))
	}
}

func TestShutdown(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	sys := NewActorSystem(v)

	// Create actor
	sys.CreateActor("actor1")

	// Shutdown
	err := sys.Shutdown()
	if err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}

	// Verify cannot create after shutdown
	_, err = sys.CreateActor("actor2")
	if err != ErrSystemShutdown {
		t.Errorf("CreateActor() after shutdown error = %v, want %v", err, ErrSystemShutdown)
	}
}

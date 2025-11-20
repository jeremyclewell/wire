package actor

import (
	"testing"

	"github.com/jeremyclewellclewell/wire/version"
)

func TestNewSystem(t *testing.T) {
	sys := NewSystem(nil)

	if sys == nil {
		t.Fatal("NewSystem() returned nil")
	}

	if sys.actors == nil {
		t.Error("NewSystem() created system with nil actors map")
	}

	if sys.ctx == nil {
		t.Error("NewSystem() created system with nil context")
	}

	if sys.cancel == nil {
		t.Error("NewSystem() created system with nil cancel function")
	}

	if sys.config == nil {
		t.Error("NewSystem() created system with nil config")
	}
}

func TestSystemCreateActor(t *testing.T) {
	sys := NewSystem(nil)
	v := version.New(1, 0, 0)

	actor, err := sys.CreateActor("test-actor", v)

	if err != nil {
		t.Fatalf("CreateActor() returned error: %v", err)
	}

	if actor == nil {
		t.Fatal("CreateActor() returned nil actor")
	}

	if actor.ID != "test-actor" {
		t.Errorf("CreateActor() created actor with ID %q, expected %q", actor.ID, "test-actor")
	}

	if sys.ActorCount() != 1 {
		t.Errorf("ActorCount() = %d, expected 1", sys.ActorCount())
	}
}

func TestSystemCreateActorDuplicate(t *testing.T) {
	sys := NewSystem(nil)
	v := version.New(1, 0, 0)

	_, err := sys.CreateActor("test-actor", v)
	if err != nil {
		t.Fatalf("First CreateActor() returned error: %v", err)
	}

	_, err = sys.CreateActor("test-actor", v)
	if err != ErrActorAlreadyExists {
		t.Errorf("Second CreateActor() error = %v, expected %v", err, ErrActorAlreadyExists)
	}
}

func TestSystemGetActor(t *testing.T) {
	sys := NewSystem(nil)
	v := version.New(1, 0, 0)

	created, _ := sys.CreateActor("test-actor", v)

	retrieved, err := sys.GetActor("test-actor")

	if err != nil {
		t.Fatalf("GetActor() returned error: %v", err)
	}

	if retrieved != created {
		t.Error("GetActor() returned different actor than created")
	}
}

func TestSystemGetActorNotFound(t *testing.T) {
	sys := NewSystem(nil)

	_, err := sys.GetActor("nonexistent")

	if err != ErrActorNotFound {
		t.Errorf("GetActor() error = %v, expected %v", err, ErrActorNotFound)
	}
}

func TestSystemRemoveActor(t *testing.T) {
	sys := NewSystem(nil)
	v := version.New(1, 0, 0)

	sys.CreateActor("test-actor", v)

	err := sys.RemoveActor("test-actor")

	if err != nil {
		t.Fatalf("RemoveActor() returned error: %v", err)
	}

	if sys.ActorCount() != 0 {
		t.Errorf("ActorCount() after removal = %d, expected 0", sys.ActorCount())
	}

	_, err = sys.GetActor("test-actor")
	if err != ErrActorNotFound {
		t.Errorf("GetActor() after removal error = %v, expected %v", err, ErrActorNotFound)
	}
}

func TestSystemRemoveActorNotFound(t *testing.T) {
	sys := NewSystem(nil)

	err := sys.RemoveActor("nonexistent")

	if err != ErrActorNotFound {
		t.Errorf("RemoveActor() error = %v, expected %v", err, ErrActorNotFound)
	}
}

func TestSystemListActors(t *testing.T) {
	sys := NewSystem(nil)
	v := version.New(1, 0, 0)

	sys.CreateActor("actor1", v)
	sys.CreateActor("actor2", v)
	sys.CreateActor("actor3", v)

	ids := sys.ListActors()

	if len(ids) != 3 {
		t.Errorf("ListActors() returned %d actors, expected 3", len(ids))
	}

	expectedIDs := map[string]bool{"actor1": true, "actor2": true, "actor3": true}
	for _, id := range ids {
		if !expectedIDs[id] {
			t.Errorf("ListActors() returned unexpected ID: %q", id)
		}
	}
}

func TestSystemShutdown(t *testing.T) {
	sys := NewSystem(nil)
	v := version.New(1, 0, 0)

	sys.CreateActor("actor1", v)
	sys.CreateActor("actor2", v)

	err := sys.Shutdown()

	if err != nil {
		t.Fatalf("Shutdown() returned error: %v", err)
	}

	if sys.ActorCount() != 0 {
		t.Errorf("ActorCount() after Shutdown = %d, expected 0", sys.ActorCount())
	}

	// Verify context is cancelled
	select {
	case <-sys.ctx.Done():
		// Expected
	default:
		t.Error("System context not cancelled after Shutdown")
	}
}

func TestSystemCreateActorAfterShutdown(t *testing.T) {
	sys := NewSystem(nil)
	v := version.New(1, 0, 0)

	sys.Shutdown()

	_, err := sys.CreateActor("test-actor", v)

	if err != ErrSystemShutdown {
		t.Errorf("CreateActor() after Shutdown error = %v, expected %v", err, ErrSystemShutdown)
	}
}

func TestSystemMaxActors(t *testing.T) {
	config := &SystemConfig{
		MaxActors:          2,
		DefaultMailboxSize: 100,
		EnablePersistence:  false,
	}
	sys := NewSystem(config)
	v := version.New(1, 0, 0)

	_, err := sys.CreateActor("actor1", v)
	if err != nil {
		t.Fatalf("CreateActor() 1 returned error: %v", err)
	}

	_, err = sys.CreateActor("actor2", v)
	if err != nil {
		t.Fatalf("CreateActor() 2 returned error: %v", err)
	}

	_, err = sys.CreateActor("actor3", v)
	if err == nil {
		t.Error("CreateActor() 3 should have failed due to MaxActors limit")
	}
}

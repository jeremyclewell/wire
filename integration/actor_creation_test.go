// Package integration provideth integration tests for Wire framework
package integration

import (
	"testing"

	"github.com/user/wire/actor"
	"github.com/user/wire/version"
)

// TestActorCreation testeth the contract for actor creation
// Per User Story 1: Given no actors exist, When developer createth a new actor with unique ID,
// Then the actor becometh available to receive messages
func TestActorCreation(t *testing.T) {
	// Arrange
	sys := actor.NewActorSystem()
	defer sys.Shutdown()

	ver := version.Version{Major: 1, Minor: 0, Build: 0}

	// Act
	a, err := sys.CreateActor("actor-1", ver)

	// Assert
	if err != nil {
		t.Fatalf("CreateActor() failed: %v", err)
	}

	if a == nil {
		t.Fatal("CreateActor() returned nil actor")
	}

	if a.ID != "actor-1" {
		t.Errorf("Actor ID = %v, want actor-1", a.ID)
	}

	// Verify actor can be retrieved
	retrieved, err := sys.GetActor("actor-1")
	if err != nil {
		t.Fatalf("GetActor() failed: %v", err)
	}

	if retrieved.ID != a.ID {
		t.Error("Retrieved actor does not match created actor")
	}

	// Verify actor hath mailbox ready to receive messages
	if a.Mailbox == nil {
		t.Error("Actor mailbox should not be nil")
	}
}

// TestMultipleActorCreation testeth creating multiple actors
func TestMultipleActorCreation(t *testing.T) {
	sys := actor.NewActorSystem()
	defer sys.Shutdown()

	ver := version.Version{Major: 1, Minor: 0, Build: 0}

	// Create multiple actors
	actors := []string{"actor-1", "actor-2", "actor-3"}
	for _, id := range actors {
		a, err := sys.CreateActor(id, ver)
		if err != nil {
			t.Fatalf("CreateActor(%v) failed: %v", id, err)
		}
		if a.ID != id {
			t.Errorf("Actor ID = %v, want %v", a.ID, id)
		}
	}

	// Verify all actors exist
	list := sys.ListActors()
	if len(list) != len(actors) {
		t.Errorf("ListActors() returned %v actors, want %v", len(list), len(actors))
	}
}

package integration

import (
	"testing"

	"github.com/user/wire/testutil"
)

// T025 [P] [US1] Contract test for actor creation
func TestActorCreation(t *testing.T) {
	ts := testutil.NewTestSystem()
	defer ts.Cleanup()

	// Given no actors exist
	actors := ts.System.ListActors()
	if len(actors) != 0 {
		t.Fatalf("expected no actors, found %d", len(actors))
	}

	// When developer createth a new actor with unique identifier
	actor, err := ts.System.CreateActor("test-actor-1")
	if err != nil {
		t.Fatalf("failed to create actor: %v", err)
	}

	// Then the actor becometh available to receive messages
	if actor.ID != "test-actor-1" {
		t.Errorf("actor ID = %v, want test-actor-1", actor.ID)
	}

	// Verify actor can be retrieved
	retrieved, err := ts.System.GetActor("test-actor-1")
	if err != nil {
		t.Fatalf("failed to retrieve actor: %v", err)
	}

	if retrieved.ID != actor.ID {
		t.Errorf("retrieved different actor")
	}

	// Verify actor has mailbox for messages
	if actor.Mailbox == nil {
		t.Error("actor mailbox not initialized")
	}
}

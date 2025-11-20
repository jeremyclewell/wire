package actor

import (
	"testing"

	"github.com/user/wire/version"
)

func TestActorStateString(t *testing.T) {
	tests := []struct {
		state    ActorState
		expected string
	}{
		{Created, "Created"},
		{Active, "Active"},
		{Paused, "Paused"},
		{Shutdown, "Shutdown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := tt.state.String()
			if result != tt.expected {
				t.Errorf("ActorState.String() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestNewActor(t *testing.T) {
	id := "test-actor-1"
	ver := version.Version{Major: 1, Minor: 0, Build: 0}

	actor := NewActor(id, ver)

	if actor.ID != id {
		t.Errorf("Actor.ID = %v, want %v", actor.ID, id)
	}

	if actor.State != Created {
		t.Errorf("Actor.State = %v, want %v", actor.State, Created)
	}

	if actor.Version != ver {
		t.Errorf("Actor.Version = %v, want %v", actor.Version, ver)
	}

	if actor.Mailbox == nil {
		t.Error("Actor.Mailbox should not be nil")
	}

	if actor.Metadata == nil {
		t.Error("Actor.Metadata should not be nil")
	}

	if actor.Context == nil {
		t.Error("Actor.Context should not be nil")
	}

	if actor.CreatedAt.IsZero() {
		t.Error("Actor.CreatedAt should be set")
	}
}

func TestActorMailboxCapacity(t *testing.T) {
	actor := NewActor("test-actor", version.Version{Major: 1, Minor: 0, Build: 0})

	// The mailbox should have a buffer
	if cap(actor.Mailbox) == 0 {
		t.Error("Actor.Mailbox should have a buffer capacity")
	}
}

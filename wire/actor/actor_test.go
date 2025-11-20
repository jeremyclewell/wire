package actor

import (
	"testing"

	"github.com/user/wire/version"
)

func TestActorStateString(t *testing.T) {
	tests := []struct {
		name     string
		state    ActorState
		expected string
	}{
		{"created state", Created, "Created"},
		{"active state", Active, "Active"},
		{"paused state", Paused, "Paused"},
		{"shutdown state", Shutdown, "Shutdown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.state.String()
			if got != tt.expected {
				t.Errorf("ActorState.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestNewActor(t *testing.T) {
	id := "test-actor"
	ver := version.NewVersion(1, 0, 0)

	actor := NewActor(id, ver)

	if actor == nil {
		t.Fatal("NewActor returned nil")
	}

	if actor.ID != id {
		t.Errorf("expected ID %v, got %v", id, actor.ID)
	}

	if actor.State != Created {
		t.Errorf("expected initial state Created, got %v", actor.State)
	}

	if actor.Mailbox == nil {
		t.Error("mailbox should be initialized")
	}

	if actor.Version != ver {
		t.Errorf("expected version %v, got %v", ver, actor.Version)
	}

	if actor.Metadata == nil {
		t.Error("metadata map should be initialized")
	}

	if actor.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}

	if actor.Context == nil {
		t.Error("context should be initialized")
	}

	if actor.cancel == nil {
		t.Error("cancel function should be initialized")
	}
}

func TestActorStateTransitions(t *testing.T) {
	actor := NewActor("test", version.NewVersion(1, 0, 0))

	// Test initial state
	if actor.State != Created {
		t.Errorf("initial state should be Created, got %v", actor.State)
	}

	// Test state transition to Active
	actor.State = Active
	if actor.State != Active {
		t.Errorf("state should be Active, got %v", actor.State)
	}

	// Test state transition to Paused
	actor.State = Paused
	if actor.State != Paused {
		t.Errorf("state should be Paused, got %v", actor.State)
	}

	// Test state transition to Shutdown
	actor.State = Shutdown
	if actor.State != Shutdown {
		t.Errorf("state should be Shutdown, got %v", actor.State)
	}
}

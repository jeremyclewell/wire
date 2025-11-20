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
			if got := tt.state.String(); got != tt.expected {
				t.Errorf("ActorState.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestNewActor(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	actor := NewActor("test-actor", v)

	if actor.ID != "test-actor" {
		t.Errorf("NewActor() ID = %v, want test-actor", actor.ID)
	}

	if actor.State != Created {
		t.Errorf("NewActor() State = %v, want Created", actor.State)
	}

	if actor.Mailbox == nil {
		t.Error("NewActor() did not initialize Mailbox")
	}

	if actor.Metadata == nil {
		t.Error("NewActor() did not initialize Metadata")
	}

	if actor.CreatedAt.IsZero() {
		t.Error("NewActor() did not set CreatedAt")
	}

	if actor.Context == nil {
		t.Error("NewActor() did not create Context")
	}

	if actor.Version != v {
		t.Errorf("NewActor() Version = %v, want %v", actor.Version, v)
	}
}

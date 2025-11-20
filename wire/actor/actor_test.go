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
			got := tt.state.String()
			if got != tt.expected {
				t.Errorf("String() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestNew(t *testing.T) {
	v := version.New(1, 0, 0)
	actor := New("actor1", v)

	t.Run("sets ID", func(t *testing.T) {
		if actor.ID != "actor1" {
			t.Errorf("ID = %q, want %q", actor.ID, "actor1")
		}
	})

	t.Run("initial state is Created", func(t *testing.T) {
		if actor.State != Created {
			t.Errorf("State = %v, want %v", actor.State, Created)
		}
	})

	t.Run("mailbox is initialized", func(t *testing.T) {
		if actor.Mailbox == nil {
			t.Error("Mailbox should be initialized")
		}
	})

	t.Run("version is set", func(t *testing.T) {
		if actor.Version != v {
			t.Errorf("Version = %v, want %v", actor.Version, v)
		}
	})

	t.Run("supports default protocol", func(t *testing.T) {
		if len(actor.SupportedProtocols) != 1 {
			t.Errorf("SupportedProtocols length = %d, want 1", len(actor.SupportedProtocols))
		}
		if actor.SupportedProtocols[0] != v {
			t.Errorf("SupportedProtocols[0] = %v, want %v", actor.SupportedProtocols[0], v)
		}
	})

	t.Run("metadata is initialized", func(t *testing.T) {
		if actor.Metadata == nil {
			t.Error("Metadata should be initialized")
		}
	})

	t.Run("timestamp is set", func(t *testing.T) {
		if actor.CreatedAt.IsZero() {
			t.Error("CreatedAt should be set")
		}
	})

	t.Run("context is initialized", func(t *testing.T) {
		if actor.Context == nil {
			t.Error("Context should be initialized")
		}
	})
}

func TestAddProtocol(t *testing.T) {
	v1 := version.New(1, 0, 0)
	v2 := version.New(2, 0, 0)

	actor := New("actor1", v1)
	actor.AddProtocol(v2)

	if len(actor.SupportedProtocols) != 2 {
		t.Errorf("SupportedProtocols length = %d, want 2", len(actor.SupportedProtocols))
	}
	if actor.SupportedProtocols[1] != v2 {
		t.Errorf("SupportedProtocols[1] = %v, want %v", actor.SupportedProtocols[1], v2)
	}
}

func TestSupportsProtocol(t *testing.T) {
	v1 := version.New(1, 0, 0)
	v1Minor := version.New(1, 5, 0)
	v2 := version.New(2, 0, 0)

	actor := New("actor1", v1)

	t.Run("supports exact version", func(t *testing.T) {
		if !actor.SupportsProtocol(v1) {
			t.Error("should support exact version")
		}
	})

	t.Run("supports compatible version", func(t *testing.T) {
		if !actor.SupportsProtocol(v1Minor) {
			t.Error("should support compatible version (same major)")
		}
	})

	t.Run("does not support incompatible version", func(t *testing.T) {
		if actor.SupportsProtocol(v2) {
			t.Error("should not support incompatible version (different major)")
		}
	})
}

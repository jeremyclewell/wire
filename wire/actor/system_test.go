package actor

import (
	"testing"

	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

func TestNewSystem(t *testing.T) {
	sys := NewSystem()

	if sys == nil {
		t.Fatal("NewSystem() returned nil")
	}

	if sys.actors == nil {
		t.Error("actors map should be initialized")
	}

	if sys.ctx == nil {
		t.Error("context should be initialized")
	}

	if sys.Count() != 0 {
		t.Errorf("new system should have 0 actors, got %d", sys.Count())
	}
}

func TestCreateActor(t *testing.T) {
	sys := NewSystem()
	v := version.New(1, 0, 0)

	t.Run("creates actor successfully", func(t *testing.T) {
		actor := New("actor1", v)
		err := sys.CreateActor(actor)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if sys.Count() != 1 {
			t.Errorf("Count() = %d, want 1", sys.Count())
		}
	})

	t.Run("rejects duplicate actor ID", func(t *testing.T) {
		actor1 := New("actor2", v)
		actor2 := New("actor2", v)

		err := sys.CreateActor(actor1)
		if err != nil {
			t.Fatalf("first create failed: %v", err)
		}

		err = sys.CreateActor(actor2)
		if err == nil {
			t.Fatal("expected error for duplicate ID")
		}
	})
}

func TestGetActor(t *testing.T) {
	sys := NewSystem()
	v := version.New(1, 0, 0)

	actor := New("actor1", v)
	sys.CreateActor(actor)

	t.Run("retrieves existing actor", func(t *testing.T) {
		retrieved, err := sys.GetActor("actor1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if retrieved.ID != "actor1" {
			t.Errorf("ID = %q, want %q", retrieved.ID, "actor1")
		}
	})

	t.Run("returns error for non-existent actor", func(t *testing.T) {
		_, err := sys.GetActor("nonexistent")
		if err == nil {
			t.Fatal("expected error for non-existent actor")
		}
	})
}

func TestListActors(t *testing.T) {
	sys := NewSystem()
	v := version.New(1, 0, 0)

	t.Run("empty system returns empty list", func(t *testing.T) {
		ids := sys.ListActors()
		if len(ids) != 0 {
			t.Errorf("len(ids) = %d, want 0", len(ids))
		}
	})

	t.Run("returns all actor IDs", func(t *testing.T) {
		sys.CreateActor(New("actor1", v))
		sys.CreateActor(New("actor2", v))
		sys.CreateActor(New("actor3", v))

		ids := sys.ListActors()
		if len(ids) != 3 {
			t.Errorf("len(ids) = %d, want 3", len(ids))
		}

		// Check all IDs are present
		idMap := make(map[string]bool)
		for _, id := range ids {
			idMap[id] = true
		}

		for _, expected := range []string{"actor1", "actor2", "actor3"} {
			if !idMap[expected] {
				t.Errorf("missing actor ID %q", expected)
			}
		}
	})
}

func TestRemoveActor(t *testing.T) {
	sys := NewSystem()
	v := version.New(1, 0, 0)

	actor := New("actor1", v)
	sys.CreateActor(actor)

	t.Run("removes existing actor", func(t *testing.T) {
		err := sys.RemoveActor("actor1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if sys.Count() != 0 {
			t.Errorf("Count() = %d, want 0", sys.Count())
		}
	})

	t.Run("returns error for non-existent actor", func(t *testing.T) {
		err := sys.RemoveActor("nonexistent")
		if err == nil {
			t.Fatal("expected error for non-existent actor")
		}
	})
}

func TestSend(t *testing.T) {
	sys := NewSystem()
	v := version.New(1, 0, 0)

	sender := New("sender", v)
	recipient := New("recipient", v)

	sys.CreateActor(sender)
	sys.CreateActor(recipient)

	t.Run("sends message successfully", func(t *testing.T) {
		msg, _ := message.New("sender", "recipient", "test message", v)
		err := sys.Send(msg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Verify message is in mailbox
		select {
		case received := <-recipient.Mailbox:
			if received.Content != "test message" {
				t.Errorf("Content = %q, want %q", received.Content, "test message")
			}
		default:
			t.Error("message not in mailbox")
		}
	})

	t.Run("returns error for non-existent recipient", func(t *testing.T) {
		msg, _ := message.New("sender", "nonexistent", "test", v)
		err := sys.Send(msg)
		if err == nil {
			t.Fatal("expected error for non-existent recipient")
		}
	})
}

func TestShutdown(t *testing.T) {
	sys := NewSystem()
	v := version.New(1, 0, 0)

	sys.CreateActor(New("actor1", v))
	sys.CreateActor(New("actor2", v))

	err := sys.Shutdown()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if sys.Count() != 0 {
		t.Errorf("Count() after shutdown = %d, want 0", sys.Count())
	}

	// Verify context is cancelled
	select {
	case <-sys.ctx.Done():
		// Expected
	default:
		t.Error("system context should be cancelled")
	}
}

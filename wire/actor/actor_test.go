package actor

import (
	"testing"

	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// TestNewActor verifyeth that NewActor createth actors with proper defaults.
func TestNewActor(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	actor := NewActor("test-actor", v)

	if actor.ID != "test-actor" {
		t.Errorf("ID = %q, want %q", actor.ID, "test-actor")
	}

	if actor.State != Created {
		t.Errorf("State = %v, want %v", actor.State, Created)
	}

	if actor.Mailbox == nil {
		t.Error("Mailbox should be initialized")
	}

	if actor.Version != v {
		t.Errorf("Version = %v, want %v", actor.Version, v)
	}

	if actor.Metadata == nil {
		t.Error("Metadata map should be initialized")
	}

	if actor.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}

	if actor.Context == nil {
		t.Error("Context should be initialized")
	}
}

// TestActorStateTransitions verifyeth actor state changes.
func TestActorStateTransitions(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	actor := NewActor("test-actor", v)

	// Initial state
	if state := actor.GetState(); state != Created {
		t.Errorf("Initial state = %v, want %v", state, Created)
	}

	// Transition to Active
	actor.mu.Lock()
	actor.setState(Active)
	actor.mu.Unlock()

	if state := actor.GetState(); state != Active {
		t.Errorf("State after activation = %v, want %v", state, Active)
	}

	// Transition to Paused
	actor.mu.Lock()
	actor.setState(Paused)
	actor.mu.Unlock()

	if state := actor.GetState(); state != Paused {
		t.Errorf("State after pause = %v, want %v", state, Paused)
	}

	// Transition to Shutdown
	actor.mu.Lock()
	actor.setState(Shutdown)
	actor.mu.Unlock()

	if state := actor.GetState(); state != Shutdown {
		t.Errorf("State after shutdown = %v, want %v", state, Shutdown)
	}
}

// TestActorStateString verifyeth state string representation.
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
				t.Errorf("State.String() = %q, want %q", result, tt.expected)
			}
		})
	}
}

// mockObserver implementeth Observer for testing.
type mockObserver struct {
	sentCount      int
	receivedCount  int
	processedCount int
	errorCount     int
}

func (m *mockObserver) OnMessageSent(msg *message.Message) {
	m.sentCount++
}

func (m *mockObserver) OnMessageReceived(msg *message.Message) {
	m.receivedCount++
}

func (m *mockObserver) OnMessageProcessed(msg *message.Message) {
	m.processedCount++
}

func (m *mockObserver) OnError(msg *message.Message, err error) {
	m.errorCount++
}

// TestAttachDetachObserver verifyeth observer management.
func TestAttachDetachObserver(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	actor := NewActor("test-actor", v)

	obs1 := &mockObserver{}
	obs2 := &mockObserver{}

	// Attach observers
	actor.AttachObserver(obs1)
	actor.AttachObserver(obs2)

	if len(actor.observers) != 2 {
		t.Errorf("Observer count = %d, want 2", len(actor.observers))
	}

	// Detach one observer
	actor.DetachObserver(obs1)

	if len(actor.observers) != 1 {
		t.Errorf("Observer count after detach = %d, want 1", len(actor.observers))
	}

	if actor.observers[0] != obs2 {
		t.Error("Wrong observer remained after detach")
	}

	// Detach non-existent observer (should not panic)
	actor.DetachObserver(obs1)

	if len(actor.observers) != 1 {
		t.Errorf("Observer count after double detach = %d, want 1", len(actor.observers))
	}
}

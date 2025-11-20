package actor

import (
	"testing"

	"github.com/user/wire/version"
)

// TestActorStateString testeth the String() method of ActorState.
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

// TestNewActor testeth actor creation.
func TestNewActor(t *testing.T) {
	v := version.New(1, 0, 0)
	actor := NewActor("test-actor", v)

	if actor.ID != "test-actor" {
		t.Errorf("ID = %v, want test-actor", actor.ID)
	}

	if actor.State != Created {
		t.Errorf("State = %v, want Created", actor.State)
	}

	if actor.Version.Equal(v) == false {
		t.Errorf("Version = %v, want %v", actor.Version, v)
	}

	if actor.Mailbox == nil {
		t.Error("Mailbox should be initialized")
	}

	if actor.Metadata == nil {
		t.Error("Metadata should be initialized")
	}

	if actor.Context == nil {
		t.Error("Context should be initialized")
	}

	if actor.CancelFunc == nil {
		t.Error("CancelFunc should be initialized")
	}

	if actor.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}

	if len(actor.SupportedProtocols) != 1 {
		t.Errorf("SupportedProtocols length = %d, want 1", len(actor.SupportedProtocols))
	}

	if !actor.SupportedProtocols[0].Equal(v) {
		t.Errorf("SupportedProtocols[0] = %v, want %v", actor.SupportedProtocols[0], v)
	}
}

// TestGetSetState testeth state management.
func TestGetSetState(t *testing.T) {
	v := version.New(1, 0, 0)
	actor := NewActor("test-actor", v)

	if state := actor.GetState(); state != Created {
		t.Errorf("GetState() = %v, want Created", state)
	}

	actor.setState(Active)
	if state := actor.GetState(); state != Active {
		t.Errorf("GetState() after setState = %v, want Active", state)
	}
}

// TestMetadata testeth metadata operations.
func TestMetadata(t *testing.T) {
	v := version.New(1, 0, 0)
	actor := NewActor("test-actor", v)

	// Set metadata
	actor.SetMetadata("key1", "value1")
	actor.SetMetadata("key2", "value2")

	// Get existing metadata
	val, ok := actor.GetMetadata("key1")
	if !ok {
		t.Error("GetMetadata(key1) should exist")
	}
	if val != "value1" {
		t.Errorf("GetMetadata(key1) = %v, want value1", val)
	}

	val, ok = actor.GetMetadata("key2")
	if !ok {
		t.Error("GetMetadata(key2) should exist")
	}
	if val != "value2" {
		t.Errorf("GetMetadata(key2) = %v, want value2", val)
	}

	// Get non-existent metadata
	_, ok = actor.GetMetadata("nonexistent")
	if ok {
		t.Error("GetMetadata(nonexistent) should not exist")
	}
}

// TestProtocolSupport testeth protocol version support.
func TestProtocolSupport(t *testing.T) {
	v1 := version.New(1, 0, 0)
	v2 := version.New(1, 1, 0)
	v3 := version.New(2, 0, 0)

	actor := NewActor("test-actor", v1)

	// Should support compatible version (same major)
	if !actor.SupportsProtocol(v2) {
		t.Error("Should support compatible version 1.1.0")
	}

	// Should not support incompatible version (different major)
	if actor.SupportsProtocol(v3) {
		t.Error("Should not support incompatible version 2.0.0")
	}

	// Add new protocol
	actor.AddProtocol(v3)

	// Now should support it
	if !actor.SupportsProtocol(v3) {
		t.Error("Should support version 2.0.0 after adding")
	}
}

// TestMailboxInitialization testeth that mailbox is properly initialized.
func TestMailboxInitialization(t *testing.T) {
	v := version.New(1, 0, 0)
	actor := NewActor("test-actor", v)

	if actor.Mailbox == nil {
		t.Fatal("Mailbox should not be nil")
	}

	// Verify mailbox is buffered
	if cap(actor.Mailbox) == 0 {
		t.Error("Mailbox should be buffered")
	}
}

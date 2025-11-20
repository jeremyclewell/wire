package actor

import (
	"testing"
	"time"

	"github.com/jeremyclewellclewell/wire/message"
	"github.com/jeremyclewellclewell/wire/version"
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
			if tt.state.String() != tt.expected {
				t.Errorf("ActorState.String() = %q, expected %q", tt.state.String(), tt.expected)
			}
		})
	}
}

func TestNewActor(t *testing.T) {
	v := version.New(1, 0, 0)
	actor := New("test-actor", v)

	if actor.ID != "test-actor" {
		t.Errorf("New() ID = %q, expected %q", actor.ID, "test-actor")
	}

	if actor.State != Created {
		t.Errorf("New() State = %v, expected %v", actor.State, Created)
	}

	if actor.Mailbox == nil {
		t.Error("New() created actor with nil Mailbox")
	}

	if len(actor.SupportedProtocols) != 1 {
		t.Errorf("New() created %d supported protocols, expected 1", len(actor.SupportedProtocols))
	}

	if actor.SupportedProtocols[0] != v {
		t.Errorf("New() SupportedProtocols[0] = %v, expected %v", actor.SupportedProtocols[0], v)
	}

	if actor.Version != v {
		t.Errorf("New() Version = %v, expected %v", actor.Version, v)
	}

	if actor.Metadata == nil {
		t.Error("New() created actor with nil Metadata")
	}

	if actor.CreatedAt.IsZero() {
		t.Error("New() created actor with zero CreatedAt")
	}

	if time.Since(actor.CreatedAt) > time.Second {
		t.Error("New() created actor with CreatedAt too far in past")
	}

	if actor.Context == nil {
		t.Error("New() created actor with nil Context")
	}

	if actor.cancel == nil {
		t.Error("New() created actor with nil cancel function")
	}
}

func TestActorGetSetState(t *testing.T) {
	v := version.New(1, 0, 0)
	actor := New("test-actor", v)

	if actor.GetState() != Created {
		t.Errorf("GetState() = %v, expected %v", actor.GetState(), Created)
	}

	actor.SetState(Active)
	if actor.GetState() != Active {
		t.Errorf("GetState() after SetState(Active) = %v, expected %v", actor.GetState(), Active)
	}

	actor.SetState(Paused)
	if actor.GetState() != Paused {
		t.Errorf("GetState() after SetState(Paused) = %v, expected %v", actor.GetState(), Paused)
	}

	actor.SetState(Shutdown)
	if actor.GetState() != Shutdown {
		t.Errorf("GetState() after SetState(Shutdown) = %v, expected %v", actor.GetState(), Shutdown)
	}
}

func TestActorSetProcessingFunc(t *testing.T) {
	v := version.New(1, 0, 0)
	actor := New("test-actor", v)

	called := false
	actor.SetProcessingFunc(func(msg *message.Message) error {
		called = true
		return nil
	})

	msg, _ := message.New("sender", "recipient", "test", v)
	err := actor.Process(msg)

	if err != nil {
		t.Errorf("Process() returned error: %v", err)
	}

	if !called {
		t.Error("Process() did not call custom processing function")
	}
}

func TestActorProcessDefault(t *testing.T) {
	v := version.New(1, 0, 0)
	actor := New("test-actor", v)

	msg, _ := message.New("sender", "recipient", "test", v)
	err := actor.Process(msg)

	if err != nil {
		t.Errorf("Process() with no custom func returned error: %v", err)
	}
}

func TestActorAttachDetachObserver(t *testing.T) {
	v := version.New(1, 0, 0)
	actor := New("test-actor", v)

	observer1 := "observer1"
	observer2 := "observer2"

	actor.AttachObserver(observer1)
	actor.AttachObserver(observer2)

	if len(actor.observers) != 2 {
		t.Errorf("After attaching 2 observers, count = %d, expected 2", len(actor.observers))
	}

	actor.DetachObserver(observer1)

	if len(actor.observers) != 1 {
		t.Errorf("After detaching 1 observer, count = %d, expected 1", len(actor.observers))
	}

	if actor.observers[0] != observer2 {
		t.Error("Wrong observer remained after detachment")
	}
}

package actor

import (
	"testing"
	"time"

	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

func TestActorStart(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	actor := NewActor("test-actor", v)

	if actor.State != Created {
		t.Errorf("initial state = %v, want Created", actor.State)
	}

	// Start actor with simple handler
	received := make(chan *message.Message, 1)
	handler := func(msg *message.Message) error {
		received <- msg
		return nil
	}

	actor.Start(handler)

	if actor.State != Active {
		t.Errorf("state after Start = %v, want Active", actor.State)
	}

	// Send a message
	msg, _ := message.NewMessage("sender", actor.ID, "test", v)
	actor.Mailbox <- msg

	// Wait for message to be processed
	select {
	case receivedMsg := <-received:
		if receivedMsg.Content != "test" {
			t.Errorf("received content = %v, want test", receivedMsg.Content)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for message processing")
	}

	actor.Stop()
}

func TestActorStop(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	actor := NewActor("test-actor", v)

	actor.Start(nil)

	err := actor.Stop()
	if err != nil {
		t.Errorf("Stop() error = %v", err)
	}

	if actor.State != Shutdown {
		t.Errorf("state after Stop = %v, want Shutdown", actor.State)
	}

	// Verify context is cancelled
	select {
	case <-actor.Context.Done():
		// Expected
	case <-time.After(100 * time.Millisecond):
		t.Error("context not cancelled after Stop")
	}
}

func TestActorPauseResume(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	actor := NewActor("test-actor", v)

	actor.Start(nil)

	if actor.State != Active {
		t.Errorf("state after Start = %v, want Active", actor.State)
	}

	actor.Pause()

	if actor.State != Paused {
		t.Errorf("state after Pause = %v, want Paused", actor.State)
	}

	actor.Resume(nil)

	if actor.State != Active {
		t.Errorf("state after Resume = %v, want Active", actor.State)
	}

	actor.Stop()
}

func TestActorStopIdempotent(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	actor := NewActor("test-actor", v)

	actor.Start(nil)

	// Stop multiple times should not error
	actor.Stop()
	err := actor.Stop()
	if err != nil {
		t.Errorf("second Stop() error = %v", err)
	}
}

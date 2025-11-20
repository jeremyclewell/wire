package actor

import (
	"testing"
	"time"

	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

func TestActorStart(t *testing.T) {
	actor := NewActor("test-actor", version.Version{Major: 1, Minor: 0, Build: 0})

	if actor.State != Created {
		t.Errorf("Initial state = %v, want Created", actor.State)
	}

	err := actor.Start()
	if err != nil {
		t.Fatalf("Start() failed: %v", err)
	}

	if actor.State != Active {
		t.Errorf("State after Start() = %v, want Active", actor.State)
	}
}

func TestActorStartAlreadyActive(t *testing.T) {
	actor := NewActor("test-actor", version.Version{Major: 1, Minor: 0, Build: 0})

	actor.Start()
	err := actor.Start()

	if err == nil {
		t.Error("Starting an already active actor should return error")
	}
}

func TestActorStop(t *testing.T) {
	actor := NewActor("test-actor", version.Version{Major: 1, Minor: 0, Build: 0})

	actor.Start()

	err := actor.Stop()
	if err != nil {
		t.Fatalf("Stop() failed: %v", err)
	}

	if actor.State != Shutdown {
		t.Errorf("State after Stop() = %v, want Shutdown", actor.State)
	}
}

func TestActorStopAlreadyShutdown(t *testing.T) {
	actor := NewActor("test-actor", version.Version{Major: 1, Minor: 0, Build: 0})

	actor.Start()
	actor.Stop()

	err := actor.Stop()
	if err == nil {
		t.Error("Stopping an already shutdown actor should return error")
	}
}

func TestActorMessageProcessing(t *testing.T) {
	actor := NewActor("test-actor", version.Version{Major: 1, Minor: 0, Build: 0})

	err := actor.Start()
	if err != nil {
		t.Fatalf("Start() failed: %v", err)
	}

	// Send a message
	msg := message.Message{
		ID:          "msg-1",
		SenderID:    "sender-1",
		RecipientID: actor.ID,
		Content:     "Test message",
		Timestamp:   time.Now(),
	}

	actor.Mailbox <- msg

	// Give it time to process
	time.Sleep(100 * time.Millisecond)

	// Check message history
	actor.mu.RLock()
	historyLen := len(actor.messageHistory)
	actor.mu.RUnlock()

	if historyLen != 1 {
		t.Errorf("Message history length = %v, want 1", historyLen)
	}

	actor.Stop()
}

func TestActorGracefulShutdown(t *testing.T) {
	actor := NewActor("test-actor", version.Version{Major: 1, Minor: 0, Build: 0})

	actor.Start()

	// Send multiple messages
	for i := 0; i < 5; i++ {
		msg := message.Message{
			ID:          string(rune('a' + i)),
			SenderID:    "sender",
			RecipientID: actor.ID,
			Content:     "Message",
			Timestamp:   time.Now(),
		}
		actor.Mailbox <- msg
	}

	// Stop the actor
	actor.Stop()

	// Give it time to clean up
	time.Sleep(100 * time.Millisecond)

	// Context should be done
	select {
	case <-actor.Context.Done():
		// Good - context was cancelled
	default:
		t.Error("Actor context should be cancelled after Stop()")
	}
}

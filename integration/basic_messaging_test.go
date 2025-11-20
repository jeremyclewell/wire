package integration

import (
	"testing"
	"time"

	"github.com/user/wire/actor"
	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// TestBasicMessaging testeth two-actor message exchange
// Per User Story 1: Given two actors exist, When one actor sendeth a text message to another,
// Then the receiving actor receiveth the exact message content
func TestBasicMessaging(t *testing.T) {
	// Arrange
	sys := actor.NewActorSystem()
	defer sys.Shutdown()

	ver := version.Version{Major: 1, Minor: 0, Build: 0}

	sender, err := sys.CreateActor("sender", ver)
	if err != nil {
		t.Fatalf("CreateActor(sender) failed: %v", err)
	}

	recipient, err := sys.CreateActor("recipient", ver)
	if err != nil {
		t.Fatalf("CreateActor(recipient) failed: %v", err)
	}

	// Start both actors
	sender.Start()
	recipient.Start()

	// Act - Send message
	msg := message.Message{
		ID:              "msg-1",
		SenderID:        sender.ID,
		RecipientID:     recipient.ID,
		Content:         "Greetings, good fellow!",
		ProtocolVersion: ver,
		Timestamp:       time.Now(),
	}

	// Route message
	err = sys.Route(msg)
	if err != nil {
		t.Fatalf("Route() failed: %v", err)
	}

	// Assert - Verify recipient received message
	select {
	case received := <-recipient.Mailbox:
		if received.Content != msg.Content {
			t.Errorf("Received content = %v, want %v", received.Content, msg.Content)
		}
		if received.SenderID != sender.ID {
			t.Errorf("Received sender = %v, want %v", received.SenderID, sender.ID)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Timeout waiting for message")
	}
}

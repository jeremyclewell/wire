package integration

import (
	"fmt"
	"testing"
	"time"

	"github.com/user/wire/actor"
	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// TestMessageHistory testeth chronological message ordering
// Per User Story 1: Given an actor hath received messages, When developer requesteth message history,
// Then all messages appeareth in chronological order with sender information
func TestMessageHistory(t *testing.T) {
	// Arrange
	sys := actor.NewActorSystem()
	defer sys.Shutdown()

	ver := version.Version{Major: 1, Minor: 0, Build: 0}

	recipient, err := sys.CreateActor("recipient", ver)
	if err != nil {
		t.Fatalf("CreateActor(recipient) failed: %v", err)
	}

	// Start actor
	recipient.Start()

	// Act - Send multiple messages
	senders := []string{"sender-1", "sender-2", "sender-3"}
	now := time.Now()

	for i, senderID := range senders {
		sender, _ := sys.CreateActor(senderID, ver)
		sender.Start()

		// Send message
		msg := message.Message{
			ID:              fmt.Sprintf("msg-%d", i+1),
			SenderID:        sender.ID,
			RecipientID:     recipient.ID,
			Content:         fmt.Sprintf("Message %d", i+1),
			ProtocolVersion: ver,
			Timestamp:       now.Add(time.Duration(i) * time.Second),
		}
		sys.Route(msg)
	}

	// Give time to process
	time.Sleep(100 * time.Millisecond)

	// Assert - Get history and verify chronological order
	history := sys.GetHistory(recipient.ID)
	if len(history) != len(senders) {
		t.Errorf("History length = %v, want %v", len(history), len(senders))
	}

	// Verify chronological order
	for i := 0; i < len(history)-1; i++ {
		if history[i].Timestamp.After(history[i+1].Timestamp) {
			t.Error("Messages not in chronological order")
		}
	}
}

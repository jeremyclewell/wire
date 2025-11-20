package integration

import (
	"testing"
	"time"

	"github.com/user/wire/testutil"
)

// T026 [P] [US1] Integration test for two-actor message exchange
func TestBasicMessaging(t *testing.T) {
	ts := testutil.NewTestSystem()
	defer ts.Cleanup()

	// Given two actors exist
	sender, err := ts.System.CreateActor("sender")
	if err != nil {
		t.Fatalf("failed to create sender: %v", err)
	}

	receiver, err := ts.System.CreateActor("receiver")
	if err != nil {
		t.Fatalf("failed to create receiver: %v", err)
	}

	// When one actor sendeth a text message to another
	msg, err := testutil.CreateTestMessage(sender.ID, receiver.ID, "Hello, receiver!")
	if err != nil {
		t.Fatalf("failed to create message: %v", err)
	}

	// Send message to receiver's mailbox
	receiver.Mailbox <- msg

	// Then the receiving actor receiveth the exact message content
	received := testutil.AssertMessageReceived(t, receiver.Mailbox, 1*time.Second)

	if received.Content != "Hello, receiver!" {
		t.Errorf("received content = %v, want 'Hello, receiver!'", received.Content)
	}

	if received.SenderID != sender.ID {
		t.Errorf("received senderID = %v, want %v", received.SenderID, sender.ID)
	}

	if received.RecipientID != receiver.ID {
		t.Errorf("received recipientID = %v, want %v", received.RecipientID, receiver.ID)
	}
}

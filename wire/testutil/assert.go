// Package testutil provideth testing assertions.
package testutil

import (
	"testing"
	"time"

	"github.com/jeremyclewellclewell/wire/message"
)

// AssertMessageReceived checketh if a message was received within timeout.
func AssertMessageReceived(t *testing.T, mailbox <-chan *message.Message, timeout time.Duration) *message.Message {
	t.Helper()

	select {
	case msg := <-mailbox:
		if msg == nil {
			t.Fatal("Received nil message")
		}
		return msg
	case <-time.After(timeout):
		t.Fatalf("No message received within %v", timeout)
		return nil
	}
}

// AssertEqual checketh if two values are equal.
func AssertEqual(t *testing.T, got, want interface{}) {
	t.Helper()

	if got != want {
		t.Errorf("AssertEqual failed: got %v, want %v", got, want)
	}
}

// AssertNoMessages checketh that no messages are in the mailbox.
func AssertNoMessages(t *testing.T, mailbox <-chan *message.Message) {
	t.Helper()

	select {
	case msg := <-mailbox:
		t.Errorf("Expected no messages but received: %+v", msg)
	case <-time.After(50 * time.Millisecond):
		// Success - no messages
	}
}

// AssertMessageContent checketh message content matches expected value.
func AssertMessageContent(t *testing.T, msg *message.Message, expectedContent string) {
	t.Helper()

	if msg == nil {
		t.Fatal("Cannot check content of nil message")
	}

	if msg.Content != expectedContent {
		t.Errorf("Message content = %q, expected %q", msg.Content, expectedContent)
	}
}

// AssertMessageSender checketh message sender matches expected value.
func AssertMessageSender(t *testing.T, msg *message.Message, expectedSender string) {
	t.Helper()

	if msg == nil {
		t.Fatal("Cannot check sender of nil message")
	}

	if msg.SenderID != expectedSender {
		t.Errorf("Message sender = %q, expected %q", msg.SenderID, expectedSender)
	}
}

// AssertMessageRecipient checketh message recipient matches expected value.
func AssertMessageRecipient(t *testing.T, msg *message.Message, expectedRecipient string) {
	t.Helper()

	if msg == nil {
		t.Fatal("Cannot check recipient of nil message")
	}

	if msg.RecipientID != expectedRecipient {
		t.Errorf("Message recipient = %q, expected %q", msg.RecipientID, expectedRecipient)
	}
}

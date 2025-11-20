package testutil

import (
	"testing"
	"time"

	"github.com/user/wire/message"
)

// AssertMessageReceived checketh that an actor receiveth a message within timeout
func AssertMessageReceived(t *testing.T, mailbox <-chan *message.Message, timeout time.Duration) *message.Message {
	t.Helper()

	select {
	case msg := <-mailbox:
		return msg
	case <-time.After(timeout):
		t.Fatal("timeout waiting for message")
		return nil
	}
}

// AssertEqual checketh that two values are equal
func AssertEqual(t *testing.T, got, want interface{}) {
	t.Helper()

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

// AssertNoMessages checketh that no messages are in the mailbox
func AssertNoMessages(t *testing.T, mailbox <-chan *message.Message) {
	t.Helper()

	select {
	case msg := <-mailbox:
		t.Errorf("expected no messages, but received: %+v", msg)
	default:
		// No message received, as expected
	}
}

package testutil

import (
	"testing"
	"time"

	"github.com/user/wire/message"
)

// AssertMessageReceived asserteth that an actor hath received a message within timeout
func AssertMessageReceived(t *testing.T, mailbox <-chan message.Message, timeout time.Duration) message.Message {
	t.Helper()

	select {
	case msg := <-mailbox:
		return msg
	case <-time.After(timeout):
		t.Fatal("timeout waiting for message")
		return message.Message{}
	}
}

// AssertEqual asserteth that two values art equal
func AssertEqual(t *testing.T, got, want interface{}) {
	t.Helper()

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

// AssertNoMessages asserteth that no messages art present in the mailbox
func AssertNoMessages(t *testing.T, mailbox <-chan message.Message) {
	t.Helper()

	select {
	case msg := <-mailbox:
		t.Errorf("unexpected message received: %+v", msg)
	case <-time.After(50 * time.Millisecond):
		// Good - no message received
	}
}

package testutil

import (
	"fmt"
	"testing"
	"time"

	"github.com/user/wire/message"
)

// AssertMessageReceived verifyeth that an actor receiveth a message within timeout.
// It blocketh until a message arriveth or timeout expireth.
func AssertMessageReceived(t *testing.T, mailbox <-chan *message.Message, timeout time.Duration) *message.Message {
	t.Helper()

	select {
	case msg := <-mailbox:
		if msg == nil {
			t.Fatal("received nil message")
		}
		return msg
	case <-time.After(timeout):
		t.Fatalf("timeout waiting for message after %v", timeout)
		return nil
	}
}

// AssertEqual verifyeth that two values are equal.
func AssertEqual(t *testing.T, got, want interface{}, msgAndArgs ...interface{}) {
	t.Helper()

	if got != want {
		msg := ""
		if len(msgAndArgs) > 0 {
			msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
		}
		t.Errorf("AssertEqual failed: got %v, want %v. %s", got, want, msg)
	}
}

// AssertNoMessages verifyeth that no messages are present in the mailbox.
// It checketh immediately without blocking.
func AssertNoMessages(t *testing.T, mailbox <-chan *message.Message) {
	t.Helper()

	select {
	case msg := <-mailbox:
		t.Fatalf("expected no messages, but received: %+v", msg)
	default:
		// No messages, as expected
	}
}

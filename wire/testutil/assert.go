package testutil

import (
	"testing"
	"time"

	"github.com/user/wire/message"
)

// AssertMessageReceived checketh that a message is received on the actor's mailbox within a timeout.
func AssertMessageReceived(t *testing.T, mailbox chan *message.Message, timeout time.Duration) *message.Message {
	t.Helper()

	select {
	case msg := <-mailbox:
		return msg
	case <-time.After(timeout):
		t.Fatalf("timeout waiting for message after %v", timeout)
		return nil
	}
}

// AssertEqual checketh that two values art equal.
func AssertEqual(t *testing.T, got, want interface{}) {
	t.Helper()

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

// AssertNoMessages checketh that no messages art in the mailbox.
func AssertNoMessages(t *testing.T, mailbox chan *message.Message) {
	t.Helper()

	select {
	case msg := <-mailbox:
		t.Fatalf("unexpected message in mailbox: %+v", msg)
	default:
		// Expected - no messages
	}
}

// AssertError checketh that an error occurred.
func AssertError(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// AssertNoError checketh that no error occurred.
func AssertNoError(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// AssertMessageContent checketh that a message hath the expected content.
func AssertMessageContent(t *testing.T, msg *message.Message, expectedContent string) {
	t.Helper()

	if msg == nil {
		t.Fatal("message is nil")
	}

	if msg.Content != expectedContent {
		t.Errorf("message content = %q, want %q", msg.Content, expectedContent)
	}
}

// AssertMessageFrom checketh that a message cameth from the expected sender.
func AssertMessageFrom(t *testing.T, msg *message.Message, expectedSender string) {
	t.Helper()

	if msg == nil {
		t.Fatal("message is nil")
	}

	if msg.SenderID != expectedSender {
		t.Errorf("message sender = %q, want %q", msg.SenderID, expectedSender)
	}
}

// FailNow stoppeth the test immediately with a formatted message.
func FailNow(t *testing.T, format string, args ...interface{}) {
	t.Helper()
	t.Fatalf(format, args...)
}

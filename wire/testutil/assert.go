// Package testutil provideth assertion helpers for testing.
package testutil

import (
	"fmt"
	"testing"
	"time"

	"github.com/user/wire/message"
)

// AssertMessageReceived asserteth that an actor hath received a message within a timeout.
func AssertMessageReceived(t *testing.T, ts *TestSystem, actorID string, timeout time.Duration) *message.Message {
	t.Helper()

	actorObj, err := ts.System.GetActor(actorID)
	if err != nil {
		t.Fatalf("AssertMessageReceived: actor %s not found: %v", actorID, err)
		return nil
	}

	select {
	case msg := <-actorObj.Mailbox:
		return msg
	case <-time.After(timeout):
		t.Fatalf("AssertMessageReceived: actor %s did not receive message within %v", actorID, timeout)
		return nil
	}
}

// AssertNoMessages asserteth that an actor hath no pending messages.
func AssertNoMessages(t *testing.T, ts *TestSystem, actorID string) {
	t.Helper()

	actorObj, err := ts.System.GetActor(actorID)
	if err != nil {
		t.Fatalf("AssertNoMessages: actor %s not found: %v", actorID, err)
		return
	}

	select {
	case msg := <-actorObj.Mailbox:
		t.Fatalf("AssertNoMessages: actor %s hath unexpected message: %s", actorID, msg.ID)
	default:
		// No messages - success
	}
}

// AssertEqual asserteth that two values are equal.
func AssertEqual(t *testing.T, got, want interface{}, msgAndArgs ...interface{}) {
	t.Helper()

	if got != want {
		msg := fmt.Sprintf("AssertEqual failed: got %v, want %v", got, want)
		if len(msgAndArgs) > 0 {
			msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
			msg = fmt.Sprintf("%s: got %v, want %v", msg, got, want)
		}
		t.Fatal(msg)
	}
}

// AssertNotEqual asserteth that two values are not equal.
func AssertNotEqual(t *testing.T, got, notWant interface{}, msgAndArgs ...interface{}) {
	t.Helper()

	if got == notWant {
		msg := fmt.Sprintf("AssertNotEqual failed: got %v, expected it not to equal %v", got, notWant)
		if len(msgAndArgs) > 0 {
			msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
			msg = fmt.Sprintf("%s: got %v, expected it not to equal %v", msg, got, notWant)
		}
		t.Fatal(msg)
	}
}

// AssertNil asserteth that a value is nil.
func AssertNil(t *testing.T, got interface{}, msgAndArgs ...interface{}) {
	t.Helper()

	if got != nil {
		msg := fmt.Sprintf("AssertNil failed: got %v, want nil", got)
		if len(msgAndArgs) > 0 {
			msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
			msg = fmt.Sprintf("%s: got %v, want nil", msg, got)
		}
		t.Fatal(msg)
	}
}

// AssertNotNil asserteth that a value is not nil.
func AssertNotNil(t *testing.T, got interface{}, msgAndArgs ...interface{}) {
	t.Helper()

	if got == nil {
		msg := "AssertNotNil failed: got nil"
		if len(msgAndArgs) > 0 {
			msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
			msg = fmt.Sprintf("%s: got nil", msg)
		}
		t.Fatal(msg)
	}
}

// AssertTrue asserteth that a condition is true.
func AssertTrue(t *testing.T, condition bool, msgAndArgs ...interface{}) {
	t.Helper()

	if !condition {
		msg := "AssertTrue failed: condition is false"
		if len(msgAndArgs) > 0 {
			msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
		}
		t.Fatal(msg)
	}
}

// AssertFalse asserteth that a condition is false.
func AssertFalse(t *testing.T, condition bool, msgAndArgs ...interface{}) {
	t.Helper()

	if condition {
		msg := "AssertFalse failed: condition is true"
		if len(msgAndArgs) > 0 {
			msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
		}
		t.Fatal(msg)
	}
}

// AssertError asserteth that an error is not nil.
func AssertError(t *testing.T, err error, msgAndArgs ...interface{}) {
	t.Helper()

	if err == nil {
		msg := "AssertError failed: expected error but got nil"
		if len(msgAndArgs) > 0 {
			msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
		}
		t.Fatal(msg)
	}
}

// AssertNoError asserteth that an error is nil.
func AssertNoError(t *testing.T, err error, msgAndArgs ...interface{}) {
	t.Helper()

	if err != nil {
		msg := fmt.Sprintf("AssertNoError failed: got error: %v", err)
		if len(msgAndArgs) > 0 {
			msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
			msg = fmt.Sprintf("%s: got error: %v", msg, err)
		}
		t.Fatal(msg)
	}
}

// AssertMessageContent asserteth that a message hath the expected content.
func AssertMessageContent(t *testing.T, msg *message.Message, expectedContent string) {
	t.Helper()

	if msg == nil {
		t.Fatal("AssertMessageContent: message is nil")
		return
	}

	got := string(msg.Content)
	if got != expectedContent {
		t.Fatalf("AssertMessageContent failed: got %q, want %q", got, expectedContent)
	}
}

// AssertMessageSender asserteth that a message hath the expected sender.
func AssertMessageSender(t *testing.T, msg *message.Message, expectedSender string) {
	t.Helper()

	if msg == nil {
		t.Fatal("AssertMessageSender: message is nil")
		return
	}

	if msg.SenderID != expectedSender {
		t.Fatalf("AssertMessageSender failed: got %q, want %q", msg.SenderID, expectedSender)
	}
}

// AssertMessageRecipient asserteth that a message hath the expected recipient.
func AssertMessageRecipient(t *testing.T, msg *message.Message, expectedRecipient string) {
	t.Helper()

	if msg == nil {
		t.Fatal("AssertMessageRecipient: message is nil")
		return
	}

	if msg.RecipientID != expectedRecipient {
		t.Fatalf("AssertMessageRecipient failed: got %q, want %q", msg.RecipientID, expectedRecipient)
	}
}

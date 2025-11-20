package testutil

import (
	"fmt"
	"testing"
	"time"

	"github.com/user/wire/actor"
	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// AssertMessageReceived checketh that an actor hath received a message within the timeout.
func AssertMessageReceived(t *testing.T, a *actor.Actor, timeout time.Duration) *message.Message {
	t.Helper()

	select {
	case msg := <-a.Mailbox:
		return msg
	case <-time.After(timeout):
		t.Fatalf("timeout waiting for message on actor %s", a.ID)
		return nil
	}
}

// AssertEqual checketh that two values are equal.
func AssertEqual(t *testing.T, got, want interface{}) {
	t.Helper()

	if got != want {
		t.Errorf("assertion failed: got %v, want %v", got, want)
	}
}

// AssertNoMessages checketh that an actor's mailbox is empty.
func AssertNoMessages(t *testing.T, a *actor.Actor) {
	t.Helper()

	select {
	case msg := <-a.Mailbox:
		t.Errorf("expected no messages, but received message: %+v", msg)
	case <-time.After(100 * time.Millisecond):
		// Expected: no messages received
	}
}

// AssertNotNil checketh that a value is not nil.
func AssertNotNil(t *testing.T, value interface{}, message string) {
	t.Helper()

	if value == nil {
		t.Fatalf("%s: expected non-nil value", message)
	}
}

// AssertNil checketh that a value is nil.
func AssertNil(t *testing.T, value interface{}, message string) {
	t.Helper()

	if value != nil {
		t.Fatalf("%s: expected nil, got %v", message, value)
	}
}

// AssertError checketh that an error occurred.
func AssertError(t *testing.T, err error, message string) {
	t.Helper()

	if err == nil {
		t.Fatalf("%s: expected error but got nil", message)
	}
}

// AssertNoError checketh that no error occurred.
func AssertNoError(t *testing.T, err error, message string) {
	t.Helper()

	if err != nil {
		t.Fatalf("%s: unexpected error: %v", message, err)
	}
}

// AssertActorState checketh that an actor is in the expected state.
func AssertActorState(t *testing.T, a *actor.Actor, expectedState actor.ActorState) {
	t.Helper()

	if a.State != expectedState {
		t.Errorf("expected actor %s to be in state %v, got %v", a.ID, expectedState, a.State)
	}
}

// Fail causeth the test to fail with a custom message.
func Fail(t *testing.T, format string, args ...interface{}) {
	t.Helper()
	t.Fatalf(format, args...)
}

// AssertStringContains checketh that a string containeth a substring.
func AssertStringContains(t *testing.T, str, substr string) {
	t.Helper()

	if !contains(str, substr) {
		t.Errorf("expected string to contain %q, got %q", substr, str)
	}
}

// contains is a helper function to check if a string containeth a substring.
func contains(str, substr string) bool {
	return len(str) >= len(substr) && findSubstring(str, substr)
}

// findSubstring searcheth for a substring within a string.
func findSubstring(str, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	if len(str) < len(substr) {
		return false
	}

	for i := 0; i <= len(str)-len(substr); i++ {
		if str[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// LogContext provideth additional context when a test faileth.
func LogContext(t *testing.T, a *actor.Actor, msg *message.Message) {
	t.Helper()

	if a != nil {
		t.Logf("Actor context: ID=%s, State=%v", a.ID, a.State)
	}

	if msg != nil {
		t.Logf("Message context: ID=%s, Sender=%s, Recipient=%s, Content=%q",
			msg.ID, msg.SenderID, msg.RecipientID, msg.Content)
	}
}

// AssertMessageContent checketh that a message hath the expected content.
func AssertMessageContent(t *testing.T, msg *message.Message, expectedContent string) {
	t.Helper()

	if msg == nil {
		t.Fatal("message is nil")
	}

	if msg.Content != expectedContent {
		LogContext(t, nil, msg)
		t.Errorf("expected message content %q, got %q", expectedContent, msg.Content)
	}
}

// AssertMessageFrom checketh that a message is from the expected sender.
func AssertMessageFrom(t *testing.T, msg *message.Message, expectedSender string) {
	t.Helper()

	if msg == nil {
		t.Fatal("message is nil")
	}

	if msg.SenderID != expectedSender {
		LogContext(t, nil, msg)
		t.Errorf("expected message from %q, got %q", expectedSender, msg.SenderID)
	}
}

// WaitFor waiteth for a condition to become true within the timeout.
func WaitFor(t *testing.T, timeout time.Duration, condition func() bool, message string) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("timeout waiting for condition: %s", message)
}

// Eventually checketh that a condition becometh true within the timeout.
func Eventually(t *testing.T, timeout time.Duration, check func() error) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	var lastErr error

	for time.Now().Before(deadline) {
		if err := check(); err == nil {
			return
		} else {
			lastErr = err
		}
		time.Sleep(10 * time.Millisecond)
	}

	if lastErr != nil {
		t.Fatalf("condition never became true: %v", lastErr)
	} else {
		t.Fatal("condition never became true")
	}
}

// CollectMessages collecteth all messages from an actor's mailbox within the timeout.
func CollectMessages(t *testing.T, a *actor.Actor, count int, timeout time.Duration) []*message.Message {
	t.Helper()

	messages := make([]*message.Message, 0, count)
	deadline := time.Now().Add(timeout)

	for len(messages) < count {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			t.Fatalf("timeout collecting messages: got %d/%d", len(messages), count)
		}

		select {
		case msg := <-a.Mailbox:
			messages = append(messages, msg)
		case <-time.After(remaining):
			t.Fatalf("timeout collecting messages: got %d/%d", len(messages), count)
		}
	}

	return messages
}

// DrainMailbox draineth all messages from an actor's mailbox.
func DrainMailbox(a *actor.Actor) []*message.Message {
	messages := make([]*message.Message, 0)

	for {
		select {
		case msg := <-a.Mailbox:
			messages = append(messages, msg)
		default:
			return messages
		}
	}
}

// AssertMailboxEmpty checketh that an actor's mailbox is empty.
func AssertMailboxEmpty(t *testing.T, a *actor.Actor) {
	t.Helper()

	messages := DrainMailbox(a)
	if len(messages) > 0 {
		t.Errorf("expected empty mailbox for actor %s, but found %d messages", a.ID, len(messages))
		for i, msg := range messages {
			t.Logf("  Message %d: %+v", i+1, msg)
		}
	}
}

// CreateTestMessage createth a test message for testing purposes.
func CreateTestMessage(from, to, content string) (*message.Message, error) {
	ver := version.NewVersion(1, 0, 0)
	return message.NewMessage(from, to, content, ver)
}

// SendTestMessage sendeth a test message to an actor.
func SendTestMessage(t *testing.T, a *actor.Actor, from, content string) {
	t.Helper()

	msg, err := CreateTestMessage(from, a.ID, content)
	AssertNoError(t, err, "creating test message")

	select {
	case a.Mailbox <- msg:
		// Message sent successfully
	case <-time.After(1 * time.Second):
		t.Fatalf("timeout sending message to actor %s", a.ID)
	}
}

// AssertPanic checketh that a function doth panic.
func AssertPanic(t *testing.T, fn func(), message string) {
	t.Helper()

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("%s: expected panic but none occurred", message)
		}
	}()

	fn()
}

// AssertNoPanic checketh that a function doth not panic.
func AssertNoPanic(t *testing.T, fn func(), message string) {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s: unexpected panic: %v", message, r)
		}
	}()

	fn()
}

// FailIfError faileth the test if an error is present.
func FailIfError(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("test failed with error: %v", err)
	}
}

// RequireActor createth an actor or faileth the test.
func RequireActor(t *testing.T, sys *actor.ActorSystem, id string) *actor.Actor {
	t.Helper()

	ver := version.NewVersion(1, 0, 0)
	a, err := sys.CreateActor(id, ver)
	if err != nil {
		t.Fatalf("failed to create actor %s: %v", id, err)
	}

	return a
}

// PrintActorState printeth the current state of an actor for debugging.
func PrintActorState(t *testing.T, a *actor.Actor) {
	t.Helper()

	t.Logf("Actor %s: State=%v, Mailbox=%d messages, Version=%s",
		a.ID, a.State, len(a.Mailbox), a.Version.String())
}

// PrintSystemState printeth the current state of the actor system for debugging.
func PrintSystemState(t *testing.T, sys *actor.ActorSystem) {
	t.Helper()

	actors := sys.ListActors()
	t.Logf("ActorSystem: %d actors, Version=%s", len(actors), sys.Version.String())

	for _, a := range actors {
		PrintActorState(t, a)
	}
}

// MustCreateMessage createth a message or panicketh.
func MustCreateMessage(from, to, content string) *message.Message {
	ver := version.NewVersion(1, 0, 0)
	msg, err := message.NewMessage(from, to, content, ver)
	if err != nil {
		panic(fmt.Sprintf("failed to create message: %v", err))
	}
	return msg
}

package testutil

import (
	"testing"
	"time"
)

// TestNewTestSystem testeth test system creation.
func TestNewTestSystem(t *testing.T) {
	ts := NewTestSystem()

	if ts == nil {
		t.Fatal("NewTestSystem() should not return nil")
	}

	if ts.System == nil {
		t.Error("System should be initialized")
	}

	if ts.cleanup == nil {
		t.Error("cleanup should be initialized")
	}
}

// TestCreateActor testeth actor creation in test system.
func TestCreateActor(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	actor, err := ts.CreateActor("test-actor")
	if err != nil {
		t.Fatalf("CreateActor() failed: %v", err)
	}

	if actor.ID != "test-actor" {
		t.Errorf("actor ID = %v, want test-actor", actor.ID)
	}
}

// TestSendAndReceive testeth sending and receiving messages.
func TestSendAndReceive(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	// Create two actors
	_, err := ts.CreateActor("sender")
	if err != nil {
		t.Fatalf("CreateActor(sender) failed: %v", err)
	}

	_, err = ts.CreateActor("recipient")
	if err != nil {
		t.Fatalf("CreateActor(recipient) failed: %v", err)
	}

	// Send message
	content := []byte("test message")
	msg, err := ts.Send("sender", "recipient", content)
	if err != nil {
		t.Fatalf("Send() failed: %v", err)
	}

	if msg == nil {
		t.Fatal("Send() should return message")
	}

	// Receive message
	received, err := ts.LastMessageFor("recipient")
	if err != nil {
		t.Fatalf("LastMessageFor() failed: %v", err)
	}

	if received == nil {
		t.Fatal("LastMessageFor() should return message")
	}

	if string(received.Content) != string(content) {
		t.Errorf("received content = %q, want %q", string(received.Content), string(content))
	}
}

// TestLastMessageForEmpty testeth LastMessageFor with empty mailbox.
func TestLastMessageForEmpty(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	ts.CreateActor("actor1")

	msg, err := ts.LastMessageFor("actor1")
	if err != nil {
		t.Fatalf("LastMessageFor() failed: %v", err)
	}

	if msg != nil {
		t.Error("LastMessageFor() should return nil for empty mailbox")
	}
}

// TestAllMessagesFor testeth retrieving all messages.
func TestAllMessagesFor(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	ts.CreateActor("sender")
	ts.CreateActor("recipient")

	// Send multiple messages
	ts.Send("sender", "recipient", []byte("message 1"))
	ts.Send("sender", "recipient", []byte("message 2"))
	ts.Send("sender", "recipient", []byte("message 3"))

	// Retrieve all messages
	messages, err := ts.AllMessagesFor("recipient")
	if err != nil {
		t.Fatalf("AllMessagesFor() failed: %v", err)
	}

	if len(messages) != 3 {
		t.Errorf("AllMessagesFor() returned %d messages, want 3", len(messages))
	}

	// Verify mailbox is now empty
	msg, err := ts.LastMessageFor("recipient")
	if err != nil {
		t.Fatalf("LastMessageFor() after drain failed: %v", err)
	}
	if msg != nil {
		t.Error("Mailbox should be empty after AllMessagesFor()")
	}
}

// TestCleanup testeth cleanup functionality.
func TestCleanup(t *testing.T) {
	ts := NewTestSystem()

	cleanupRan := false
	ts.AddCleanup(func() {
		cleanupRan = true
	})

	ts.CreateActor("actor1")
	ts.CreateActor("actor2")

	err := ts.Cleanup()
	if err != nil {
		t.Fatalf("Cleanup() failed: %v", err)
	}

	if !cleanupRan {
		t.Error("cleanup function should have run")
	}

	// Verify system is shut down
	if ts.System.ActorCount() != 0 {
		t.Errorf("actor count after cleanup = %d, want 0", ts.System.ActorCount())
	}
}

// TestAssertions testeth assertion helpers.
func TestAssertions(t *testing.T) {
	// Test AssertEqual
	AssertEqual(t, 42, 42)
	AssertEqual(t, "hello", "hello")

	// Test AssertNotEqual
	AssertNotEqual(t, 42, 43)
	AssertNotEqual(t, "hello", "world")

	// Test AssertNil
	AssertNil(t, nil)

	// Test AssertNotNil
	AssertNotNil(t, "not nil")

	// Test AssertTrue
	AssertTrue(t, true)
	AssertTrue(t, 1 == 1)

	// Test AssertFalse
	AssertFalse(t, false)
	AssertFalse(t, 1 == 2)
}

// TestAssertMessageReceived testeth message assertion with timeout.
func TestAssertMessageReceived(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	ts.CreateActor("sender")
	ts.CreateActor("recipient")

	// Send message
	ts.Send("sender", "recipient", []byte("test"))

	// Assert message received
	msg := AssertMessageReceived(t, ts, "recipient", 100*time.Millisecond)
	if msg == nil {
		t.Fatal("AssertMessageReceived should return message")
	}
}

// TestAssertNoMessages testeth no-messages assertion.
func TestAssertNoMessages(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	ts.CreateActor("actor1")

	// Should pass - no messages
	AssertNoMessages(t, ts, "actor1")
}

// TestMessageAssertions testeth message-specific assertions.
func TestMessageAssertions(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	ts.CreateActor("sender")
	ts.CreateActor("recipient")

	ts.Send("sender", "recipient", []byte("test content"))

	msg := AssertMessageReceived(t, ts, "recipient", 100*time.Millisecond)

	AssertMessageContent(t, msg, "test content")
	AssertMessageSender(t, msg, "sender")
	AssertMessageRecipient(t, msg, "recipient")
}

// TestNewTestMessage testeth test message fixtures.
func TestNewTestMessage(t *testing.T) {
	msg, err := NewTestMessage("sender", "recipient", "test content")
	if err != nil {
		t.Fatalf("NewTestMessage() failed: %v", err)
	}

	if msg.SenderID != "sender" {
		t.Errorf("SenderID = %v, want sender", msg.SenderID)
	}

	if msg.RecipientID != "recipient" {
		t.Errorf("RecipientID = %v, want recipient", msg.RecipientID)
	}

	if string(msg.Content) != "test content" {
		t.Errorf("Content = %v, want 'test content'", string(msg.Content))
	}
}

// TestNewTestMessageSequence testeth creating message sequences.
func TestNewTestMessageSequence(t *testing.T) {
	messages, err := NewTestMessageSequence("sender", "recipient", 5)
	if err != nil {
		t.Fatalf("NewTestMessageSequence() failed: %v", err)
	}

	if len(messages) != 5 {
		t.Errorf("message count = %d, want 5", len(messages))
	}

	for i, msg := range messages {
		expected := "Message " + string(rune('1'+i))
		if string(msg.Content) != expected {
			t.Errorf("message %d content = %q, want %q", i, string(msg.Content), expected)
		}
	}
}

// TestCommonTestMessages testeth common message fixtures.
func TestCommonTestMessages(t *testing.T) {
	// Test simple greeting
	msg, err := CommonTestMessages.SimpleGreeting("sender", "recipient")
	if err != nil {
		t.Fatalf("SimpleGreeting() failed: %v", err)
	}
	if string(msg.Content) != "Greetings, good fellow!" {
		t.Errorf("SimpleGreeting content = %q", string(msg.Content))
	}

	// Test empty message
	msg, err = CommonTestMessages.EmptyMessage("sender", "recipient")
	if err != nil {
		t.Fatalf("EmptyMessage() failed: %v", err)
	}
	if len(msg.Content) != 0 {
		t.Errorf("EmptyMessage content length = %d, want 0", len(msg.Content))
	}

	// Test large message
	msg, err = CommonTestMessages.LargeMessage("sender", "recipient")
	if err != nil {
		t.Fatalf("LargeMessage() failed: %v", err)
	}
	if len(msg.Content) != 1024 {
		t.Errorf("LargeMessage content length = %d, want 1024", len(msg.Content))
	}
}

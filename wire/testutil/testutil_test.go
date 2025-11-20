package testutil

import (
	"testing"
	"time"

	"github.com/jeremyclewellclewell/wire/message"
	"github.com/jeremyclewellclewell/wire/version"
)

func TestNewTestSystem(t *testing.T) {
	ts := NewTestSystem(t)

	if ts == nil {
		t.Fatal("NewTestSystem() returned nil")
	}

	if ts.system == nil {
		t.Error("NewTestSystem() created TestSystem with nil system")
	}

	if ts.t != t {
		t.Error("NewTestSystem() created TestSystem with wrong testing.T")
	}
}

func TestTestSystemCreateActor(t *testing.T) {
	ts := NewTestSystem(t)
	v := version.New(1, 0, 0)

	actor := ts.CreateActor("test-actor", v)

	if actor == nil {
		t.Fatal("CreateActor() returned nil")
	}

	if actor.ID != "test-actor" {
		t.Errorf("CreateActor() created actor with ID %q, expected %q", actor.ID, "test-actor")
	}
}

func TestTestSystemGetActor(t *testing.T) {
	ts := NewTestSystem(t)
	v := version.New(1, 0, 0)

	created := ts.CreateActor("test-actor", v)
	retrieved := ts.GetActor("test-actor")

	if retrieved != created {
		t.Error("GetActor() returned different actor than created")
	}
}

func TestAssertMessageReceived(t *testing.T) {
	mailbox := make(chan *message.Message, 1)
	msg := TestMessage("sender", "recipient", "test content")

	mailbox <- msg

	received := AssertMessageReceived(t, mailbox, 100*time.Millisecond)

	if received.Content != "test content" {
		t.Errorf("Received message content = %q, expected %q", received.Content, "test content")
	}
}

func TestAssertNoMessages(t *testing.T) {
	mailbox := make(chan *message.Message, 1)

	// Should not fail - mailbox is empty
	AssertNoMessages(t, mailbox)
}

func TestAssertEqual(t *testing.T) {
	AssertEqual(t, 42, 42)
	AssertEqual(t, "hello", "hello")
}

func TestAssertMessageContent(t *testing.T) {
	msg := TestMessage("sender", "recipient", "test content")

	AssertMessageContent(t, msg, "test content")
}

func TestAssertMessageSender(t *testing.T) {
	msg := TestMessage("sender", "recipient", "test content")

	AssertMessageSender(t, msg, "sender")
}

func TestAssertMessageRecipient(t *testing.T) {
	msg := TestMessage("sender", "recipient", "test content")

	AssertMessageRecipient(t, msg, "recipient")
}

func TestTestMessage(t *testing.T) {
	msg := TestMessage("sender", "recipient", "content")

	if msg == nil {
		t.Fatal("TestMessage() returned nil")
	}

	if msg.SenderID != "sender" {
		t.Errorf("TestMessage() SenderID = %q, expected %q", msg.SenderID, "sender")
	}

	if msg.RecipientID != "recipient" {
		t.Errorf("TestMessage() RecipientID = %q, expected %q", msg.RecipientID, "recipient")
	}

	if msg.Content != "content" {
		t.Errorf("TestMessage() Content = %q, expected %q", msg.Content, "content")
	}
}

func TestTestVersion(t *testing.T) {
	v := TestVersion()

	if v.Major != 1 || v.Minor != 0 || v.Build != 0 {
		t.Errorf("TestVersion() = %v, expected 1.0.0", v)
	}
}

func TestTestVersionWithMajor(t *testing.T) {
	v := TestVersionWithMajor(2)

	if v.Major != 2 || v.Minor != 0 || v.Build != 0 {
		t.Errorf("TestVersionWithMajor(2) = %v, expected 2.0.0", v)
	}
}

func TestTestSystemAddCleanup(t *testing.T) {
	ts := NewTestSystem(t)

	ts.AddCleanup(func() {
		// Cleanup function
	})

	// Cleanup will be called by t.Cleanup() automatically
	// We can't test it directly here, but we can verify it was registered
	if len(ts.cleanup) != 1 {
		t.Errorf("AddCleanup() did not register cleanup function")
	}
}

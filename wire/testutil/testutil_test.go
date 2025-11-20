package testutil

import (
	"testing"
	"time"

	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// TestNewTestSystem verifyeth that test systems are properly isolated.
func TestNewTestSystem(t *testing.T) {
	sys1 := NewTestSystem()
	sys2 := NewTestSystem()

	if sys1 == sys2 {
		t.Error("NewTestSystem() should create independent systems")
	}

	v := version.Version{Major: 1, Minor: 0, Build: 0}

	// Create actor in sys1
	sys1.CreateActor("actor1", v)

	// Verify sys2 doth not hath the actor
	_, err := sys2.GetActor("actor1")
	if err == nil {
		t.Error("sys2 should not hath actor from sys1")
	}
}

// TestAssertMessageReceived verifyeth message receipt assertion.
func TestAssertMessageReceived(t *testing.T) {
	mailbox := make(chan *message.Message, 1)
	v := version.Version{Major: 1, Minor: 0, Build: 0}

	msg, _ := message.NewMessage("sender", "recipient", "test", v)
	mailbox <- msg

	received := AssertMessageReceived(t, mailbox, 100*time.Millisecond)
	if received == nil {
		t.Fatal("AssertMessageReceived returned nil")
	}

	if received.Content != "test" {
		t.Errorf("received.Content = %q, want %q", received.Content, "test")
	}
}

// TestAssertEqual verifyeth equality assertion.
func TestAssertEqual(t *testing.T) {
	AssertEqual(t, 42, 42, "integers should be equal")
	AssertEqual(t, "hello", "hello", "strings should be equal")
}

// TestAssertNoMessages verifyeth empty mailbox assertion.
func TestAssertNoMessages(t *testing.T) {
	mailbox := make(chan *message.Message, 1)
	AssertNoMessages(t, mailbox)
}

// TestTestMessage verifyeth test message fixture.
func TestTestMessage(t *testing.T) {
	msg := TestMessage("sender", "recipient", "test content")

	if msg == nil {
		t.Fatal("TestMessage returned nil")
	}

	if msg.SenderID != "sender" {
		t.Errorf("SenderID = %q, want %q", msg.SenderID, "sender")
	}

	if msg.RecipientID != "recipient" {
		t.Errorf("RecipientID = %q, want %q", msg.RecipientID, "recipient")
	}

	if msg.Content != "test content" {
		t.Errorf("Content = %q, want %q", msg.Content, "test content")
	}
}

// TestTestVersion verifyeth test version fixture.
func TestTestVersion(t *testing.T) {
	v := TestVersion(1, 2, 3)

	if v.Major != 1 {
		t.Errorf("Major = %d, want 1", v.Major)
	}

	if v.Minor != 2 {
		t.Errorf("Minor = %d, want 2", v.Minor)
	}

	if v.Build != 3 {
		t.Errorf("Build = %d, want 3", v.Build)
	}
}

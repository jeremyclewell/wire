package testutil

import (
	"testing"
	"time"
)

func TestNewTestSystem(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	if ts.System == nil {
		t.Fatal("NewTestSystem() did not create system")
	}

	if ts.cleanup == nil {
		t.Error("NewTestSystem() did not initialize cleanup slice")
	}
}

func TestTestSystemCleanup(t *testing.T) {
	ts := NewTestSystem()

	called := false
	ts.AddCleanup(func() {
		called = true
	})

	ts.Cleanup()

	if !called {
		t.Error("Cleanup() did not execute cleanup functions")
	}
}

func TestCreateTestActor(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	actor, err := CreateTestActor(ts.System, "test-actor")
	if err != nil {
		t.Fatalf("CreateTestActor() error = %v", err)
	}

	if actor.ID != "test-actor" {
		t.Errorf("CreateTestActor() ID = %v, want test-actor", actor.ID)
	}
}

func TestCreateTestMessage(t *testing.T) {
	msg, err := CreateTestMessage("sender", "recipient", "test content")
	if err != nil {
		t.Fatalf("CreateTestMessage() error = %v", err)
	}

	if msg.SenderID != "sender" {
		t.Errorf("CreateTestMessage() SenderID = %v, want sender", msg.SenderID)
	}

	if msg.RecipientID != "recipient" {
		t.Errorf("CreateTestMessage() RecipientID = %v, want recipient", msg.RecipientID)
	}

	if msg.Content != "test content" {
		t.Errorf("CreateTestMessage() Content = %v, want test content", msg.Content)
	}
}

func TestAssertNoMessages(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	actor, _ := CreateTestActor(ts.System, "test-actor")

	// This should not fail
	AssertNoMessages(t, actor.Mailbox)
}

func TestAssertEqual(t *testing.T) {
	// This test just verifies the function exists and can be called
	AssertEqual(t, 1, 1)
}

func TestAssertMessageReceivedWithMessage(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	actor, _ := CreateTestActor(ts.System, "test-actor")

	// Send a message
	msg, _ := CreateTestMessage("sender", "test-actor", "test")
	actor.Mailbox <- msg

	// This should receive the message
	received := AssertMessageReceived(t, actor.Mailbox, 100*time.Millisecond)
	if received.Content != "test" {
		t.Errorf("AssertMessageReceived() got content %v, want test", received.Content)
	}
}

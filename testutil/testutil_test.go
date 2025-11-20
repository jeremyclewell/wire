package testutil

import (
	"testing"
	"time"

	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

func TestNewTestSystem(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	if ts == nil {
		t.Fatal("NewTestSystem() returned nil")
	}

	if ts.System == nil {
		t.Error("TestSystem.System should not be nil")
	}
}

func TestTestSystemCleanup(t *testing.T) {
	ts := NewTestSystem()

	cleaned := false
	ts.AddCleanup(func() {
		cleaned = true
	})

	ts.Cleanup()

	if !cleaned {
		t.Error("Cleanup function was not called")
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
		t.Errorf("Actor.ID = %v, want test-actor", actor.ID)
	}
}

func TestCreateTestMessage(t *testing.T) {
	msg := CreateTestMessage("sender-1", "recipient-1", "Test content")

	if msg.SenderID != "sender-1" {
		t.Errorf("Message.SenderID = %v, want sender-1", msg.SenderID)
	}

	if msg.RecipientID != "recipient-1" {
		t.Errorf("Message.RecipientID = %v, want recipient-1", msg.RecipientID)
	}

	if msg.Content != "Test content" {
		t.Errorf("Message.Content = %v, want 'Test content'", msg.Content)
	}

	if msg.ID == "" {
		t.Error("Message.ID should not be empty")
	}
}

func TestAssertEqual(t *testing.T) {
	// This test cannot truly test failure case, but we can verify it compiles
	AssertEqual(t, 1, 1)
	AssertEqual(t, "hello", "hello")
}

func TestAssertNoMessages(t *testing.T) {
	mailbox := make(chan message.Message, 1)

	// Should pass - no messages
	AssertNoMessages(t, mailbox)
}

func TestAssertMessageReceived(t *testing.T) {
	mailbox := make(chan message.Message, 1)

	testMsg := message.Message{
		ID:          "test-msg",
		SenderID:    "sender",
		RecipientID: "recipient",
		Content:     "test",
		Timestamp:   time.Now(),
		ProtocolVersion: version.Version{Major: 1, Minor: 0, Build: 0},
	}

	mailbox <- testMsg

	received := AssertMessageReceived(t, mailbox, 100*time.Millisecond)

	if received.ID != testMsg.ID {
		t.Errorf("Received message ID = %v, want %v", received.ID, testMsg.ID)
	}
}

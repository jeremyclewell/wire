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

	if ts.System == nil {
		t.Fatal("System should be initialized")
	}

	if ts.cleanup == nil {
		t.Fatal("cleanup should be initialized")
	}
}

func TestCreateActor(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	v := version.New(1, 0, 0)

	t.Run("creates actor successfully", func(t *testing.T) {
		actor, err := ts.CreateActor("test-actor", v)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if actor.ID != "test-actor" {
			t.Errorf("ID = %q, want %q", actor.ID, "test-actor")
		}

		// Verify actor is in system
		retrieved, err := ts.System.GetActor("test-actor")
		if err != nil {
			t.Fatalf("actor not in system: %v", err)
		}

		if retrieved.ID != actor.ID {
			t.Error("retrieved actor does not match created actor")
		}
	})

	t.Run("cleanup is registered", func(t *testing.T) {
		initialCleanupCount := len(ts.cleanup)
		ts.CreateActor("cleanup-test", v)
		if len(ts.cleanup) != initialCleanupCount+1 {
			t.Error("cleanup function should be registered")
		}
	})
}

func TestAssertMessageReceived(t *testing.T) {
	mailbox := make(chan *message.Message, 10)

	t.Run("receives message within timeout", func(t *testing.T) {
		msg := MustNewTestMessage("sender", "recipient", "test")
		go func() {
			mailbox <- msg
		}()

		received := AssertMessageReceived(t, mailbox, 100*time.Millisecond)
		if received.Content != "test" {
			t.Errorf("Content = %q, want %q", received.Content, "test")
		}
	})
}

func TestAssertEqual(t *testing.T) {
	AssertEqual(t, 1, 1)
	AssertEqual(t, "hello", "hello")
}

func TestAssertNoMessages(t *testing.T) {
	mailbox := make(chan *message.Message, 10)
	AssertNoMessages(t, mailbox)
}

func TestAssertMessageContent(t *testing.T) {
	msg := MustNewTestMessage("sender", "recipient", "test content")
	AssertMessageContent(t, msg, "test content")
}

func TestAssertMessageFrom(t *testing.T) {
	msg := MustNewTestMessage("sender", "recipient", "content")
	AssertMessageFrom(t, msg, "sender")
}

func TestNewTestActor(t *testing.T) {
	v := version.New(1, 0, 0)
	actor := NewTestActor("test", v)

	if actor == nil {
		t.Fatal("actor should not be nil")
	}

	if actor.Version != v {
		t.Errorf("Version = %v, want %v", actor.Version, v)
	}
}

func TestMustNewTestMessage(t *testing.T) {
	msg := MustNewTestMessage("sender", "recipient", "content")

	if msg.Content != "content" {
		t.Errorf("Content = %q, want %q", msg.Content, "content")
	}

	if msg.SenderID != "sender" {
		t.Errorf("SenderID = %q, want %q", msg.SenderID, "sender")
	}

	if msg.RecipientID != "recipient" {
		t.Errorf("RecipientID = %q, want %q", msg.RecipientID, "recipient")
	}
}

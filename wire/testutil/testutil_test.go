package testutil

import (
	"testing"
	"time"

	"github.com/user/wire/actor"
)

func TestNewTestSystem(t *testing.T) {
	ts := NewTestSystem()

	if ts == nil {
		t.Fatal("NewTestSystem returned nil")
	}

	if ts.System == nil {
		t.Error("test system should have actor system")
	}

	if ts.cleanup == nil {
		t.Error("cleanup slice should be initialized")
	}

	// Cleanup
	ts.Cleanup()
}

func TestCreateTestActor(t *testing.T) {
	a := CreateTestActor("test-actor")

	if a == nil {
		t.Fatal("CreateTestActor returned nil")
	}

	if a.ID != "test-actor" {
		t.Errorf("expected actor ID 'test-actor', got %v", a.ID)
	}

	if a.Version != DefaultVersion {
		t.Errorf("expected default version, got %v", a.Version)
	}
}

func TestTestSystemCreateActor(t *testing.T) {
	ts := NewTestSystem()
	defer ts.Cleanup()

	a, err := ts.CreateActor("test-actor")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if a == nil {
		t.Fatal("CreateActor returned nil")
	}

	if a.ID != "test-actor" {
		t.Errorf("expected actor ID 'test-actor', got %v", a.ID)
	}
}

func TestTestSystemCleanup(t *testing.T) {
	ts := NewTestSystem()

	cleanupCalled := false
	ts.AddCleanup(func() {
		cleanupCalled = true
	})

	ts.Cleanup()

	if !cleanupCalled {
		t.Error("cleanup function was not called")
	}
}

func TestCreateSimpleMessage(t *testing.T) {
	msg := CreateSimpleMessage("actor1", "actor2", "test content")

	if msg == nil {
		t.Fatal("CreateSimpleMessage returned nil")
	}

	if msg.SenderID != "actor1" {
		t.Errorf("expected sender 'actor1', got %v", msg.SenderID)
	}

	if msg.RecipientID != "actor2" {
		t.Errorf("expected recipient 'actor2', got %v", msg.RecipientID)
	}

	if msg.Content != "test content" {
		t.Errorf("expected content 'test content', got %v", msg.Content)
	}
}

func TestCreateTestProtocol(t *testing.T) {
	p := CreateTestProtocol()

	if p.Name != TestProtocolName {
		t.Errorf("expected protocol name %v, got %v", TestProtocolName, p.Name)
	}

	if p.Version != DefaultVersion {
		t.Errorf("expected default version, got %v", p.Version)
	}

	if len(p.Capabilities) == 0 {
		t.Error("protocol should have capabilities")
	}

	if len(p.FormatRules) == 0 {
		t.Error("protocol should have format rules")
	}
}

func TestNewMockActor(t *testing.T) {
	mock := NewMockActor("mock-actor")

	if mock == nil {
		t.Fatal("NewMockActor returned nil")
	}

	if mock.Actor == nil {
		t.Error("mock actor should have underlying actor")
	}

	if mock.ReceivedMessages == nil {
		t.Error("received messages should be initialized")
	}

	if mock.SentMessages == nil {
		t.Error("sent messages should be initialized")
	}
}

func TestMockActorReceiveMessage(t *testing.T) {
	mock := NewMockActor("mock-actor")
	msg := CreateSimpleMessage("sender", "mock-actor", "test")

	mock.ReceiveMessage(msg)

	if len(mock.ReceivedMessages) != 1 {
		t.Errorf("expected 1 received message, got %d", len(mock.ReceivedMessages))
	}

	if mock.GetLastReceived() != msg {
		t.Error("last received message should match")
	}
}

func TestMockActorSendMessage(t *testing.T) {
	mock := NewMockActor("mock-actor")
	msg := CreateSimpleMessage("mock-actor", "recipient", "test")

	mock.SendMessage(msg)

	if len(mock.SentMessages) != 1 {
		t.Errorf("expected 1 sent message, got %d", len(mock.SentMessages))
	}

	if mock.GetLastSent() != msg {
		t.Error("last sent message should match")
	}
}

func TestMessageBuilder(t *testing.T) {
	msg := NewMessageBuilder().
		From("actor1").
		To("actor2").
		WithContent("test content").
		WithCorrelation("corr-123").
		WithHeader("key1", "value1").
		Build()

	if msg.SenderID != "actor1" {
		t.Errorf("expected sender 'actor1', got %v", msg.SenderID)
	}

	if msg.RecipientID != "actor2" {
		t.Errorf("expected recipient 'actor2', got %v", msg.RecipientID)
	}

	if msg.Content != "test content" {
		t.Errorf("expected content 'test content', got %v", msg.Content)
	}

	if msg.CorrelationID != "corr-123" {
		t.Errorf("expected correlation ID 'corr-123', got %v", msg.CorrelationID)
	}

	if msg.Headers["key1"] != "value1" {
		t.Errorf("expected header 'key1'='value1', got %v", msg.Headers["key1"])
	}
}

func TestAssertEqual(t *testing.T) {
	// This is a meta-test: testing our test utilities
	// We can't easily test failures without causing the test to fail
	AssertEqual(t, 1, 1)
	AssertEqual(t, "hello", "hello")
}

func TestAssertMessageReceived(t *testing.T) {
	a := CreateTestActor("test-actor")
	msg := CreateSimpleMessage("sender", "test-actor", "test")

	// Send message to mailbox
	go func() {
		time.Sleep(10 * time.Millisecond)
		a.Mailbox <- msg
	}()

	// Should receive the message
	received := AssertMessageReceived(t, a, 1*time.Second)

	if received.ID != msg.ID {
		t.Error("received message should match sent message")
	}
}

func TestAssertNoMessages(t *testing.T) {
	a := CreateTestActor("test-actor")

	// Mailbox is empty, should pass
	AssertNoMessages(t, a)
}

func TestCreateActorPair(t *testing.T) {
	sys := actor.NewActorSystem(DefaultVersion)

	a1, a2, err := CreateActorPair(sys, "actor1", "actor2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if a1 == nil || a2 == nil {
		t.Fatal("CreateActorPair returned nil actors")
	}

	if a1.ID != "actor1" {
		t.Errorf("expected first actor ID 'actor1', got %v", a1.ID)
	}

	if a2.ID != "actor2" {
		t.Errorf("expected second actor ID 'actor2', got %v", a2.ID)
	}
}

func TestCreateActorGroup(t *testing.T) {
	sys := actor.NewActorSystem(DefaultVersion)

	ids := []string{"actor1", "actor2", "actor3"}
	actors, err := CreateActorGroup(sys, ids)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(actors) != 3 {
		t.Errorf("expected 3 actors, got %d", len(actors))
	}

	for i, a := range actors {
		if a.ID != ids[i] {
			t.Errorf("expected actor %d to have ID %v, got %v", i, ids[i], a.ID)
		}
	}
}

func TestDrainMailbox(t *testing.T) {
	a := CreateTestActor("test-actor")

	// Add some messages
	msg1 := CreateSimpleMessage("sender", "test-actor", "msg1")
	msg2 := CreateSimpleMessage("sender", "test-actor", "msg2")

	a.Mailbox <- msg1
	a.Mailbox <- msg2

	// Drain mailbox
	messages := DrainMailbox(a)

	if len(messages) != 2 {
		t.Errorf("expected 2 messages, got %d", len(messages))
	}

	// Mailbox should now be empty
	if len(a.Mailbox) != 0 {
		t.Error("mailbox should be empty after draining")
	}
}

func TestAssertActorState(t *testing.T) {
	a := CreateTestActor("test-actor")

	// Initial state should be Created
	AssertActorState(t, a, actor.Created)

	// Change state
	a.State = actor.Active
	AssertActorState(t, a, actor.Active)
}

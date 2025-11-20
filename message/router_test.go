package message

import (
	"testing"
	"time"

	"github.com/user/wire/version"
)

// mockActorSystem is a mock implementation for testing
type mockActorSystem struct {
	mailboxes map[string]chan Message
}

func (m *mockActorSystem) GetMailbox(actorID string) (chan<- Message, error) {
	mailbox, exists := m.mailboxes[actorID]
	if !exists {
		return nil, ErrRecipientNotFound
	}
	return mailbox, nil
}

func newMockSystem() *mockActorSystem {
	return &mockActorSystem{
		mailboxes: make(map[string]chan Message),
	}
}

func (m *mockActorSystem) addActor(id string, bufferSize int) {
	m.mailboxes[id] = make(chan Message, bufferSize)
}

func TestNewRouter(t *testing.T) {
	sys := newMockSystem()
	router := NewRouter(sys)

	if router == nil {
		t.Fatal("NewRouter() returned nil")
	}

	if router.system == nil {
		t.Error("Router.system should not be nil")
	}
}

func TestRouteSuccess(t *testing.T) {
	sys := newMockSystem()
	sys.addActor("recipient", 10)

	router := NewRouter(sys)

	msg := Message{
		ID:              "msg-1",
		SenderID:        "sender",
		RecipientID:     "recipient",
		Content:         "Test message",
		ProtocolVersion: version.Version{Major: 1, Minor: 0, Build: 0},
		Timestamp:       time.Now(),
	}

	err := router.Route(msg)
	if err != nil {
		t.Fatalf("Route() failed: %v", err)
	}

	// Verify message was delivered
	select {
	case received := <-sys.mailboxes["recipient"]:
		if received.ID != msg.ID {
			t.Errorf("Received message ID = %v, want %v", received.ID, msg.ID)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Timeout waiting for message")
	}
}

func TestRouteInvalidMessage(t *testing.T) {
	sys := newMockSystem()
	sys.addActor("recipient", 10)

	router := NewRouter(sys)

	// Missing sender - invalid message
	msg := Message{
		ID:          "msg-1",
		SenderID:    "",
		RecipientID: "recipient",
		Content:     "Test",
	}

	err := router.Route(msg)
	if err == nil {
		t.Error("Route() should fail for invalid message")
	}
}

func TestRouteRecipientNotFound(t *testing.T) {
	sys := newMockSystem()
	router := NewRouter(sys)

	msg := Message{
		ID:              "msg-1",
		SenderID:        "sender",
		RecipientID:     "nonexistent",
		Content:         "Test",
		ProtocolVersion: version.Version{Major: 1, Minor: 0, Build: 0},
		Timestamp:       time.Now(),
	}

	err := router.Route(msg)
	if err != ErrRecipientNotFound {
		t.Errorf("Route() error = %v, want ErrRecipientNotFound", err)
	}
}

func TestRouteBackpressure(t *testing.T) {
	sys := newMockSystem()
	sys.addActor("recipient", 0) // No buffer - will block

	router := NewRouter(sys)

	msg := Message{
		ID:              "msg-1",
		SenderID:        "sender",
		RecipientID:     "recipient",
		Content:         "Test",
		ProtocolVersion: version.Version{Major: 1, Minor: 0, Build: 0},
		Timestamp:       time.Now(),
	}

	// This should timeout due to full mailbox
	err := router.Route(msg)
	if err != ErrMailboxFull {
		t.Errorf("Route() error = %v, want ErrMailboxFull", err)
	}
}

package message

import (
	"testing"
	"time"

	"github.com/user/wire/version"
)

// Mock actor registry for testing
type mockRegistry struct {
	mailboxes map[string]chan *Message
	states    map[string]string
}

func newMockRegistry() *mockRegistry {
	return &mockRegistry{
		mailboxes: make(map[string]chan *Message),
		states:    make(map[string]string),
	}
}

func (m *mockRegistry) AddActor(id string, state string) {
	m.mailboxes[id] = make(chan *Message, 10)
	m.states[id] = state
}

func (m *mockRegistry) GetActorMailbox(id string) (chan<- *Message, error) {
	mailbox, ok := m.mailboxes[id]
	if !ok {
		return nil, ErrActorNotFound
	}
	return mailbox, nil
}

func (m *mockRegistry) GetActorState(id string) (string, error) {
	state, ok := m.states[id]
	if !ok {
		return "", ErrActorNotFound
	}
	return state, nil
}

func (m *mockRegistry) GetMessages(id string) []*Message {
	mailbox := m.mailboxes[id]
	messages := make([]*Message, 0)
	for {
		select {
		case msg := <-mailbox:
			messages = append(messages, msg)
		default:
			return messages
		}
	}
}

func TestNewRouter(t *testing.T) {
	registry := newMockRegistry()
	router := NewRouter(registry)

	if router == nil {
		t.Fatal("NewRouter() returned nil")
	}

	if router.registry == nil {
		t.Error("NewRouter() did not set registry")
	}
}

func TestRouteSuccess(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	registry := newMockRegistry()
	registry.AddActor("receiver", "Active")

	router := NewRouter(registry)

	msg, _ := NewMessage("sender", "receiver", "test message", v)

	err := router.Route(msg)
	if err != nil {
		t.Errorf("Route() error = %v", err)
	}

	// Verify message was delivered
	messages := registry.GetMessages("receiver")
	if len(messages) != 1 {
		t.Errorf("expected 1 message, got %d", len(messages))
	}

	if messages[0].Content != "test message" {
		t.Errorf("message content = %v, want 'test message'", messages[0].Content)
	}
}

func TestRouteActorNotFound(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	registry := newMockRegistry()
	router := NewRouter(registry)

	msg, _ := NewMessage("sender", "nonexistent", "test", v)

	err := router.Route(msg)
	if err != ErrActorNotFound {
		t.Errorf("Route() error = %v, want ErrActorNotFound", err)
	}
}

func TestRouteActorShutdown(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	registry := newMockRegistry()
	registry.AddActor("receiver", "Shutdown")

	router := NewRouter(registry)

	msg, _ := NewMessage("sender", "receiver", "test", v)

	err := router.Route(msg)
	if err != ErrActorNotActive {
		t.Errorf("Route() error = %v, want ErrActorNotActive", err)
	}
}

func TestRouteBackpressure(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	registry := newMockRegistry()

	// Create actor with small mailbox (capacity 1)
	registry.mailboxes["receiver"] = make(chan *Message, 1)
	registry.states["receiver"] = "Active"

	router := NewRouter(registry)
	router.SetTimeout(100 * time.Millisecond)

	// Fill the mailbox
	msg1, _ := NewMessage("sender", "receiver", "msg1", v)
	router.Route(msg1)

	// Try to send another (should timeout due to backpressure)
	msg2, _ := NewMessage("sender", "receiver", "msg2", v)
	err := router.Route(msg2)

	if err != ErrMailboxFull {
		t.Errorf("Route() with full mailbox error = %v, want ErrMailboxFull", err)
	}
}

func TestSetTimeout(t *testing.T) {
	registry := newMockRegistry()
	router := NewRouter(registry)

	router.SetTimeout(10 * time.Second)

	if router.timeout != 10*time.Second {
		t.Errorf("SetTimeout() did not update timeout")
	}
}

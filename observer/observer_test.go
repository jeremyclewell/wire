package observer

import (
	"testing"
	"time"

	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

func TestMessageEvent(t *testing.T) {
	msg := message.Message{
		ID:              "msg-1",
		SenderID:        "sender",
		RecipientID:     "recipient",
		Content:         "Test",
		ProtocolVersion: version.Version{Major: 1, Minor: 0, Build: 0},
		Timestamp:       time.Now(),
	}

	event := NewMessageEvent(MessageSent, msg, "actor-1")

	if event.Type != MessageSent {
		t.Errorf("Event.Type = %v, want MessageSent", event.Type)
	}

	if event.Message.ID != msg.ID {
		t.Errorf("Event.Message.ID = %v, want %v", event.Message.ID, msg.ID)
	}

	if event.ActorID != "actor-1" {
		t.Errorf("Event.ActorID = %v, want actor-1", event.ActorID)
	}

	if event.Timestamp.IsZero() {
		t.Error("Event.Timestamp should not be zero")
	}
}

func TestEventTypes(t *testing.T) {
	types := []EventType{
		MessageSent,
		MessageReceived,
		MessageProcessed,
		ActorCreated,
		ActorStarted,
		ActorStopped,
	}

	// Just verify they're defined
	for _, eventType := range types {
		if eventType == "" {
			t.Error("Event type should not be empty")
		}
	}
}

func TestBaseObserver(t *testing.T) {
	// Observer with no filter
	obs1 := NewBaseObserver(nil)

	msg := message.Message{
		ID:          "msg-1",
		SenderID:    "sender",
		RecipientID: "recipient",
		Content:     "Test",
		Timestamp:   time.Now(),
	}

	event := NewMessageEvent(MessageSent, msg, "actor-1")

	if !obs1.ShouldNotify(event) {
		t.Error("Observer with no filter should notify all events")
	}

	// Observer with filter
	filter := func(e MessageEvent) bool {
		return e.ActorID == "actor-1"
	}

	obs2 := NewBaseObserver(filter)

	if !obs2.ShouldNotify(event) {
		t.Error("Event should pass filter for actor-1")
	}

	event2 := NewMessageEvent(MessageSent, msg, "actor-2")
	if obs2.ShouldNotify(event2) {
		t.Error("Event should not pass filter for actor-2")
	}
}

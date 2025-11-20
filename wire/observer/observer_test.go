package observer

import (
	"errors"
	"testing"

	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

func TestNewMessageSentEvent(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	msg, _ := message.NewMessage("sender", "receiver", "test", v)

	event := NewMessageSentEvent(msg)

	if event.Type != EventMessageSent {
		t.Errorf("event Type = %v, want EventMessageSent", event.Type)
	}

	if event.Message != msg {
		t.Error("event Message not set correctly")
	}

	if event.ActorID != "sender" {
		t.Errorf("event ActorID = %v, want sender", event.ActorID)
	}
}

func TestNewMessageReceivedEvent(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	msg, _ := message.NewMessage("sender", "receiver", "test", v)

	event := NewMessageReceivedEvent(msg)

	if event.Type != EventMessageReceived {
		t.Errorf("event Type = %v, want EventMessageReceived", event.Type)
	}

	if event.ActorID != "receiver" {
		t.Errorf("event ActorID = %v, want receiver", event.ActorID)
	}
}

func TestNewMessageProcessedEvent(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	msg, _ := message.NewMessage("sender", "receiver", "test", v)

	event := NewMessageProcessedEvent(msg, "receiver")

	if event.Type != EventMessageProcessed {
		t.Errorf("event Type = %v, want EventMessageProcessed", event.Type)
	}

	if event.ActorID != "receiver" {
		t.Errorf("event ActorID = %v, want receiver", event.ActorID)
	}
}

func TestNewErrorEvent(t *testing.T) {
	err := errors.New("test error")
	event := NewErrorEvent("actor1", err)

	if event.Type != EventError {
		t.Errorf("event Type = %v, want EventError", event.Type)
	}

	if event.Error != err {
		t.Error("event Error not set correctly")
	}

	if event.ActorID != "actor1" {
		t.Errorf("event ActorID = %v, want actor1", event.ActorID)
	}
}

func TestBasicObserver(t *testing.T) {
	observer := NewBasicObserver()

	if len(observer.Events) != 0 {
		t.Errorf("new observer has %d events, want 0", len(observer.Events))
	}

	v := version.Version{Major: 1, Minor: 0, Build: 0}
	msg, _ := message.NewMessage("sender", "receiver", "test", v)
	event := NewMessageSentEvent(msg)

	observer.OnEvent(event)

	if len(observer.Events) != 1 {
		t.Errorf("observer has %d events after OnEvent, want 1", len(observer.Events))
	}

	events := observer.GetEvents()
	if len(events) != 1 {
		t.Errorf("GetEvents() returned %d events, want 1", len(events))
	}

	observer.Clear()
	if len(observer.Events) != 0 {
		t.Errorf("observer has %d events after Clear, want 0", len(observer.Events))
	}
}

func TestFilteredObserver(t *testing.T) {
	basicObs := NewBasicObserver()

	// Create filter that only allows MessageSent events
	filter := func(event *MessageEvent) bool {
		return event.Type == EventMessageSent
	}

	filtered := NewFilteredObserver(basicObs, filter)

	v := version.Version{Major: 1, Minor: 0, Build: 0}
	msg, _ := message.NewMessage("sender", "receiver", "test", v)

	// Send MessageSent event (should pass filter)
	sentEvent := NewMessageSentEvent(msg)
	filtered.OnEvent(sentEvent)

	// Send MessageReceived event (should be filtered out)
	receivedEvent := NewMessageReceivedEvent(msg)
	filtered.OnEvent(receivedEvent)

	// Check that only one event was recorded
	if len(basicObs.Events) != 1 {
		t.Errorf("filtered observer recorded %d events, want 1", len(basicObs.Events))
	}

	if basicObs.Events[0].Type != EventMessageSent {
		t.Errorf("recorded event type = %v, want EventMessageSent", basicObs.Events[0].Type)
	}
}

func TestFilteredObserverNilFilter(t *testing.T) {
	basicObs := NewBasicObserver()
	filtered := NewFilteredObserver(basicObs, nil)

	v := version.Version{Major: 1, Minor: 0, Build: 0}
	msg, _ := message.NewMessage("sender", "receiver", "test", v)

	event := NewMessageSentEvent(msg)
	filtered.OnEvent(event)

	// With nil filter, all events should pass through
	if len(basicObs.Events) != 1 {
		t.Errorf("filtered observer with nil filter recorded %d events, want 1", len(basicObs.Events))
	}
}

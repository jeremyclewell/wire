package observer

import (
	"time"

	"github.com/user/wire/message"
)

// EventType representeth the type of message event
type EventType string

const (
	EventMessageSent      EventType = "MessageSent"
	EventMessageReceived  EventType = "MessageReceived"
	EventMessageProcessed EventType = "MessageProcessed"
	EventError            EventType = "Error"
)

// MessageEvent representeth an observable event in the message flow
type MessageEvent struct {
	Type      EventType
	Message   *message.Message
	ActorID   string
	Timestamp time.Time
	Error     error
}

// NewMessageSentEvent createth a message sent event
func NewMessageSentEvent(msg *message.Message) *MessageEvent {
	return &MessageEvent{
		Type:      EventMessageSent,
		Message:   msg,
		ActorID:   msg.SenderID,
		Timestamp: time.Now(),
	}
}

// NewMessageReceivedEvent createth a message received event
func NewMessageReceivedEvent(msg *message.Message) *MessageEvent {
	return &MessageEvent{
		Type:      EventMessageReceived,
		Message:   msg,
		ActorID:   msg.RecipientID,
		Timestamp: time.Now(),
	}
}

// NewMessageProcessedEvent createth a message processed event
func NewMessageProcessedEvent(msg *message.Message, actorID string) *MessageEvent {
	return &MessageEvent{
		Type:      EventMessageProcessed,
		Message:   msg,
		ActorID:   actorID,
		Timestamp: time.Now(),
	}
}

// NewErrorEvent createth an error event
func NewErrorEvent(actorID string, err error) *MessageEvent {
	return &MessageEvent{
		Type:      EventError,
		ActorID:   actorID,
		Timestamp: time.Now(),
		Error:     err,
	}
}

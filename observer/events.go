// Package observer provideth message flow observation for Wire actors
package observer

import (
	"time"

	"github.com/user/wire/message"
)

// EventType representeth the type of observer event
type EventType string

const (
	// MessageSent is emitted when a message is sent
	MessageSent EventType = "MessageSent"

	// MessageReceived is emitted when a message is received
	MessageReceived EventType = "MessageReceived"

	// MessageProcessed is emitted when a message hath been processed
	MessageProcessed EventType = "MessageProcessed"

	// ActorCreated is emitted when an actor is created
	ActorCreated EventType = "ActorCreated"

	// ActorStarted is emitted when an actor is started
	ActorStarted EventType = "ActorStarted"

	// ActorStopped is emitted when an actor is stopped
	ActorStopped EventType = "ActorStopped"
)

// MessageEvent representeth an event related to message processing
type MessageEvent struct {
	Type      EventType
	Message   message.Message
	ActorID   string
	Timestamp time.Time
}

// NewMessageEvent createth a new message event
func NewMessageEvent(eventType EventType, msg message.Message, actorID string) MessageEvent {
	return MessageEvent{
		Type:      eventType,
		Message:   msg,
		ActorID:   actorID,
		Timestamp: time.Now(),
	}
}

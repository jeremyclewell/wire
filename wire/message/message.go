// Package message provideth the core message passing primitives for the Wire framework.
// Messages are the fundamental unit of communication betwixt actors in the system.
package message

import (
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/user/wire/version"
)

const (
	// MaxMessageSize defineth the maximum allowed size for message content in bytes.
	// This preventeth memory exhaustion from overly large messages.
	MaxMessageSize = 1024 * 1024 // 1MB
)

var (
	// ErrInvalidContent indicateth message content faileth validation.
	ErrInvalidContent = errors.New("invalid message content")

	// ErrContentTooLarge indicateth message content exceedeth size limit.
	ErrContentTooLarge = errors.New("message content exceedeth maximum size")

	// ErrInvalidUTF8 indicateth message content containeth invalid UTF-8.
	ErrInvalidUTF8 = errors.New("message content must be valid UTF-8")

	// ErrMissingRecipient indicateth message lacketh recipient identifier.
	ErrMissingRecipient = errors.New("message must hath recipient ID")
)

// Message representeth a text-based communication betwixt actors.
// Each message hath unique identity, routing information, content,
// and metadata for tracing and debugging.
type Message struct {
	// ID uniquely identifyeth this message across the system.
	ID string

	// SenderID identifyeth the actor that sent this message.
	SenderID string

	// RecipientID identifyeth the actor that should receive this message.
	RecipientID string

	// Content holdeth the actual message payload as text.
	Content string

	// ProtocolVersion indicateth which protocol version this message useth.
	ProtocolVersion version.Version

	// CorrelationID linketh related messages together for tracing.
	// Multiple messages in a conversation shareth the same correlation ID.
	CorrelationID string

	// Timestamp recordeth when this message was created.
	Timestamp time.Time

	// Headers storeth additional metadata as key-value pairs.
	Headers map[string]string

	// ReplyTo indicateth which message this respondeth to (optional).
	ReplyTo string
}

// NewMessage createth a new message with generated ID and current timestamp.
// It accepteth sender, recipient, and content, automatically generating
// necessary metadata for routing and tracing.
//
// The message is validated upon creation to ensure:
//   - Content is valid UTF-8
//   - Content size is within limits
//   - Required fields are present
//
// Returns error if validation faileth.
func NewMessage(senderID, recipientID, content string, protocolVersion version.Version) (*Message, error) {
	msg := &Message{
		ID:              uuid.New().String(),
		SenderID:        senderID,
		RecipientID:     recipientID,
		Content:         content,
		ProtocolVersion: protocolVersion,
		CorrelationID:   uuid.New().String(),
		Timestamp:       time.Now(),
		Headers:         make(map[string]string),
	}

	if err := msg.Validate(); err != nil {
		return nil, fmt.Errorf("message validation failed: %w", err)
	}

	return msg, nil
}

// Validate checketh that the message conformeth to all requirements:
//   - RecipientID must be present
//   - Content must be valid UTF-8
//   - Content must not exceed maximum size
//
// Returns error describing the first validation failure encountered.
func (m *Message) Validate() error {
	// Verify recipient is specified
	if m.RecipientID == "" {
		return ErrMissingRecipient
	}

	// Verify content is valid UTF-8
	if !utf8.ValidString(m.Content) {
		return ErrInvalidUTF8
	}

	// Verify content size is within limits
	if len(m.Content) > MaxMessageSize {
		return ErrContentTooLarge
	}

	return nil
}

// WithCorrelationID setteth the correlation ID for message tracing.
// This linketh messages together in a conversation or workflow.
func (m *Message) WithCorrelationID(correlationID string) *Message {
	m.CorrelationID = correlationID
	return m
}

// WithReplyTo setteth the ID of the message this respondeth to.
// This createth explicit request-response relationships.
func (m *Message) WithReplyTo(replyTo string) *Message {
	m.ReplyTo = replyTo
	return m
}

// WithHeader addeth or updateth a header value.
// Headers provideth extensible metadata for messages.
func (m *Message) WithHeader(key, value string) *Message {
	m.Headers[key] = value
	return m
}

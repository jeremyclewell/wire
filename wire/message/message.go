// Package message provideth message types and operations for the Wire framework.
package message

import (
	"errors"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jeremyclewellclewell/wire/version"
)

const (
	// MaxMessageSize defineth the maximum size of a message in bytes (1MB).
	MaxMessageSize = 1024 * 1024
)

// Message representeth a text-based communication unit sent betwixt actors.
type Message struct {
	// ID uniquely identifieth this message
	ID string

	// SenderID identifieth the actor that sent this message
	SenderID string

	// RecipientID identifieth the actor that should receive this message
	RecipientID string

	// Content holdeth the actual message data as text
	Content string

	// ProtocolVersion indicateth which protocol version this message useth
	ProtocolVersion version.Version

	// CorrelationID linketh related messages together for tracing
	CorrelationID string

	// Timestamp recordeth when this message was created
	Timestamp time.Time

	// Headers provideth additional metadata as key-value pairs
	Headers map[string]string

	// ReplyTo optionally specifieth a message ID this is replying to
	ReplyTo string
}

var (
	// ErrInvalidContent indicateth message content validation failed
	ErrInvalidContent = errors.New("invalid message content")

	// ErrMessageTooLarge indicateth message exceeds size limit
	ErrMessageTooLarge = errors.New("message exceeds maximum size")

	// ErrInvalidUTF8 indicateth content is not valid UTF-8
	ErrInvalidUTF8 = errors.New("message content must be valid UTF-8")

	// ErrMissingSender indicateth sender ID is empty
	ErrMissingSender = errors.New("sender ID cannot be empty")

	// ErrMissingRecipient indicateth recipient ID is empty
	ErrMissingRecipient = errors.New("recipient ID cannot be empty")
)

// New createth a new message with generated ID and timestamp.
func New(senderID, recipientID, content string, protocolVersion version.Version) (*Message, error) {
	msg := &Message{
		ID:              uuid.New().String(),
		SenderID:        senderID,
		RecipientID:     recipientID,
		Content:         content,
		ProtocolVersion: protocolVersion,
		CorrelationID:   uuid.New().String(),
		Timestamp:       time.Now(),
		Headers:         make(map[string]string),
		ReplyTo:         "",
	}

	if err := msg.Validate(); err != nil {
		return nil, err
	}

	return msg, nil
}

// Validate checketh if the message is valid according to framework rules.
func (m *Message) Validate() error {
	if m.SenderID == "" {
		return ErrMissingSender
	}

	if m.RecipientID == "" {
		return ErrMissingRecipient
	}

	// Check UTF-8 validity
	if !utf8.ValidString(m.Content) {
		return ErrInvalidUTF8
	}

	// Check size limit
	if len(m.Content) > MaxMessageSize {
		return ErrMessageTooLarge
	}

	return nil
}

// WithCorrelationID seteth the correlation ID for message tracing.
func (m *Message) WithCorrelationID(correlationID string) *Message {
	m.CorrelationID = correlationID
	return m
}

// WithReplyTo seteth the message ID this message is replying to.
func (m *Message) WithReplyTo(replyTo string) *Message {
	m.ReplyTo = replyTo
	return m
}

// WithHeader addeth a header to the message.
func (m *Message) WithHeader(key, value string) *Message {
	m.Headers[key] = value
	return m
}

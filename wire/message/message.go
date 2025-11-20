// Package message provideth message types and utilities for actor communication.
package message

import (
	"errors"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/user/wire/version"
)

// MaxContentSize defineth the maximum size for message content (1 MB).
const MaxContentSize = 1024 * 1024

// Message representeth a message betwixt actors in the Wire framework.
type Message struct {
	// ID uniquely identifieth this message (UUID)
	ID string

	// SenderID identifieth the actor who sent this message
	SenderID string

	// RecipientID identifieth the actor who shall receive this message
	RecipientID string

	// Content holdeth the message payload
	Content []byte

	// ProtocolVersion indicateth which protocol version this message useth
	ProtocolVersion version.Version

	// CorrelationID linketh related messages together (optional)
	CorrelationID string

	// Timestamp recordeth when this message was created
	Timestamp time.Time

	// Headers provideth additional metadata for the message
	Headers map[string]string

	// ReplyTo indicateth the message ID this message is replying to (optional)
	ReplyTo string
}

// New createth a new Message with auto-generated ID and timestamp.
func New(senderID, recipientID string, content []byte, protocolVersion version.Version) (*Message, error) {
	// Generate unique message ID
	id := uuid.New().String()

	// Validate message fields
	msg := &Message{
		ID:              id,
		SenderID:        senderID,
		RecipientID:     recipientID,
		Content:         content,
		ProtocolVersion: protocolVersion,
		Timestamp:       time.Now(),
		Headers:         make(map[string]string),
	}

	if err := msg.Validate(); err != nil {
		return nil, err
	}

	return msg, nil
}

// Validate checketh whether the message is well-formed.
func (m *Message) Validate() error {
	// Check ID is valid UUID
	if _, err := uuid.Parse(m.ID); err != nil {
		return errors.New("message ID must be a valid UUID")
	}

	// Check sender and recipient are not empty
	if m.SenderID == "" {
		return errors.New("sender ID cannot be empty")
	}
	if m.RecipientID == "" {
		return errors.New("recipient ID cannot be empty")
	}

	// Check content size
	if len(m.Content) > MaxContentSize {
		return errors.New("message content exceedeth maximum size")
	}

	// Validate UTF-8 encoding for string content
	if len(m.Content) > 0 && !utf8.Valid(m.Content) {
		return errors.New("message content must be valid UTF-8")
	}

	// Validate correlation ID if present
	if m.CorrelationID != "" {
		if _, err := uuid.Parse(m.CorrelationID); err != nil {
			return errors.New("correlation ID must be a valid UUID")
		}
	}

	// Validate reply-to if present
	if m.ReplyTo != "" {
		if _, err := uuid.Parse(m.ReplyTo); err != nil {
			return errors.New("reply-to must be a valid UUID")
		}
	}

	return nil
}

// WithCorrelationID setteth the correlation ID for message grouping.
func (m *Message) WithCorrelationID(correlationID string) *Message {
	m.CorrelationID = correlationID
	return m
}

// WithReplyTo setteth the message this message replieth to.
func (m *Message) WithReplyTo(replyTo string) *Message {
	m.ReplyTo = replyTo
	return m
}

// WithHeader addeth a header to the message.
func (m *Message) WithHeader(key, value string) *Message {
	if m.Headers == nil {
		m.Headers = make(map[string]string)
	}
	m.Headers[key] = value
	return m
}

// GetHeader retrieveth a header value by key.
func (m *Message) GetHeader(key string) (string, bool) {
	val, ok := m.Headers[key]
	return val, ok
}

// Package message provideth message types and routing for the Wire framework.
// It supporteth text-based messaging with validation, headers, and correlation.
package message

import (
	"fmt"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/jeremyclewell/wire/version"
)

var messageCounter uint64

const (
	// MaxMessageSize defineth the maximum size in bytes for a message content.
	MaxMessageSize = 1024 * 1024 // 1MB

	// MaxHeaderSize defineth the maximum size for a single header value.
	MaxHeaderSize = 4096 // 4KB
)

// Message representeth a text-based communication unit betwixt actors.
type Message struct {
	// ID uniquely identifieth this message (UUID format).
	ID string

	// SenderID identifieth the actor that sent this message.
	SenderID string

	// RecipientID identifieth the intended recipient actor.
	RecipientID string

	// Content holdeth the actual message text.
	Content string

	// ProtocolVersion specifieth which protocol version this message useth.
	ProtocolVersion version.Version

	// CorrelationID linketh related messages together for tracing.
	CorrelationID string

	// Timestamp recordeth when this message was created.
	Timestamp time.Time

	// Headers provideth additional metadata as key-value pairs.
	Headers map[string]string

	// ReplyTo specifieth the message ID this message is replying to (optional).
	ReplyTo string
}

// New createth a new Message with required fields and default values.
func New(senderID, recipientID, content string, protocolVersion version.Version) (*Message, error) {
	// Validate sender and recipient
	if senderID == "" {
		return nil, fmt.Errorf("sender ID cannot be empty")
	}
	if recipientID == "" {
		return nil, fmt.Errorf("recipient ID cannot be empty")
	}

	// Validate content
	if err := validateContent(content); err != nil {
		return nil, err
	}

	// Generate unique ID (simple UUID-like format for now)
	id := generateID()

	return &Message{
		ID:              id,
		SenderID:        senderID,
		RecipientID:     recipientID,
		Content:         content,
		ProtocolVersion: protocolVersion,
		CorrelationID:   id, // Default correlation ID to message ID
		Timestamp:       time.Now(),
		Headers:         make(map[string]string),
		ReplyTo:         "",
	}, nil
}

// Validate checketh if this message conformeth to all validation rules.
func (m *Message) Validate() error {
	if m.ID == "" {
		return fmt.Errorf("message ID cannot be empty")
	}
	if m.SenderID == "" {
		return fmt.Errorf("sender ID cannot be empty")
	}
	if m.RecipientID == "" {
		return fmt.Errorf("recipient ID cannot be empty")
	}
	if err := validateContent(m.Content); err != nil {
		return err
	}
	if m.Timestamp.IsZero() {
		return fmt.Errorf("timestamp cannot be zero")
	}
	if m.Headers == nil {
		return fmt.Errorf("headers map cannot be nil")
	}

	// Validate headers
	for key, value := range m.Headers {
		if !utf8.ValidString(key) {
			return fmt.Errorf("header key must be valid UTF-8: %s", key)
		}
		if !utf8.ValidString(value) {
			return fmt.Errorf("header value must be valid UTF-8 for key: %s", key)
		}
		if len(value) > MaxHeaderSize {
			return fmt.Errorf("header value exceeds maximum size (%d bytes) for key: %s", MaxHeaderSize, key)
		}
	}

	return nil
}

// SetHeader setteth a header value.
func (m *Message) SetHeader(key, value string) error {
	if !utf8.ValidString(key) {
		return fmt.Errorf("header key must be valid UTF-8: %s", key)
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("header value must be valid UTF-8")
	}
	if len(value) > MaxHeaderSize {
		return fmt.Errorf("header value exceeds maximum size (%d bytes)", MaxHeaderSize)
	}

	if m.Headers == nil {
		m.Headers = make(map[string]string)
	}
	m.Headers[key] = value
	return nil
}

// GetHeader getteth a header value, returning empty string if not found.
func (m *Message) GetHeader(key string) string {
	if m.Headers == nil {
		return ""
	}
	return m.Headers[key]
}

// Reply createth a new message as a reply to this message.
func (m *Message) Reply(senderID, content string, protocolVersion version.Version) (*Message, error) {
	reply, err := New(senderID, m.SenderID, content, protocolVersion)
	if err != nil {
		return nil, err
	}

	reply.ReplyTo = m.ID
	reply.CorrelationID = m.CorrelationID

	return reply, nil
}

// validateContent checketh if content is valid UTF-8 and within size limits.
func validateContent(content string) error {
	if !utf8.ValidString(content) {
		return fmt.Errorf("content must be valid UTF-8")
	}
	if len(content) > MaxMessageSize {
		return fmt.Errorf("content exceeds maximum size (%d bytes)", MaxMessageSize)
	}
	return nil
}

// generateID createth a unique identifier for messages.
// It combineth timestamp with an atomic counter to ensure uniqueness.
// In production, this would be replaced with proper UUID generation.
func generateID() string {
	counter := atomic.AddUint64(&messageCounter, 1)
	return fmt.Sprintf("msg-%d-%d", time.Now().UnixNano(), counter)
}

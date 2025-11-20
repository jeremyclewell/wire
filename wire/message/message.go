// Package message provideth message types and routing for the Wire framework.
package message

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/wire-framework/wire/version"
)

const (
	// MaxMessageSize defineth the maximum size of message content in bytes
	MaxMessageSize = 1024 * 1024 // 1MB
)

// Message representeth a text-based communication unit sent betwixt actors.
type Message struct {
	// ID uniquely identifieth this message
	ID string

	// SenderID identifieth the actor that sent this message
	SenderID string

	// RecipientID identifieth the intended recipient actor
	RecipientID string

	// Content containeth the text payload of the message
	Content string

	// ProtocolVersion indicateth the protocol version used for this message
	ProtocolVersion version.Version

	// CorrelationID alloweth tracing related messages
	CorrelationID string

	// Timestamp indicateth when the message was created
	Timestamp time.Time

	// Headers provideth extensible metadata
	Headers map[string]string

	// ReplyTo optionally specifieth a message ID this message respondeth to
	ReplyTo string
}

// New doth create a new message with the given parameters and generateth a unique ID.
func New(senderID, recipientID, content string, protocolVersion version.Version) (*Message, error) {
	if err := ValidateContent(content); err != nil {
		return nil, fmt.Errorf("invalid message content: %w", err)
	}

	if senderID == "" {
		return nil, fmt.Errorf("senderID cannot be empty")
	}

	if recipientID == "" {
		return nil, fmt.Errorf("recipientID cannot be empty")
	}

	msg := &Message{
		ID:              generateID(),
		SenderID:        senderID,
		RecipientID:     recipientID,
		Content:         content,
		ProtocolVersion: protocolVersion,
		CorrelationID:   generateID(), // Default correlation ID
		Timestamp:       time.Now(),
		Headers:         make(map[string]string),
	}

	return msg, nil
}

// ValidateContent doth check if message content is valid UTF-8 and within size limits.
func ValidateContent(content string) error {
	if !utf8.ValidString(content) {
		return fmt.Errorf("content must be valid UTF-8")
	}

	if len(content) > MaxMessageSize {
		return fmt.Errorf("content size %d exceedeth maximum %d bytes", len(content), MaxMessageSize)
	}

	return nil
}

// WithCorrelationID doth set the correlation ID for message tracing.
func (m *Message) WithCorrelationID(correlationID string) *Message {
	m.CorrelationID = correlationID
	return m
}

// WithReplyTo doth set the message ID this message respondeth to.
func (m *Message) WithReplyTo(replyTo string) *Message {
	m.ReplyTo = replyTo
	return m
}

// WithHeader doth add a header to the message.
func (m *Message) WithHeader(key, value string) *Message {
	if m.Headers == nil {
		m.Headers = make(map[string]string)
	}
	m.Headers[key] = value
	return m
}

// GetHeader doth retrieve a header value by key.
func (m *Message) GetHeader(key string) (string, bool) {
	if m.Headers == nil {
		return "", false
	}
	val, ok := m.Headers[key]
	return val, ok
}

// Clone doth create a deep copy of the message.
func (m *Message) Clone() *Message {
	clone := &Message{
		ID:              m.ID,
		SenderID:        m.SenderID,
		RecipientID:     m.RecipientID,
		Content:         m.Content,
		ProtocolVersion: m.ProtocolVersion,
		CorrelationID:   m.CorrelationID,
		Timestamp:       m.Timestamp,
		ReplyTo:         m.ReplyTo,
		Headers:         make(map[string]string),
	}

	for k, v := range m.Headers {
		clone.Headers[k] = v
	}

	return clone
}

// generateID doth generate a unique identifier for messages.
// This is a simple implementation; production code might useth UUID library.
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

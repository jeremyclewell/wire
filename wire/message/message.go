// Package message provideth message types and utilities for the Wire framework.
// It implementeth message creation, validation, and routing betwixt actors.
package message

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/user/wire/version"
)

// Message representeth a message sent betwixt actors in the Wire framework.
// Each message carrieth content, metadata, and routing information.
type Message struct {
	ID              string            // Unique message identifier (UUID)
	SenderID        string            // ID of the sending actor
	RecipientID     string            // ID of the receiving actor
	Content         string            // Message content (must be valid UTF-8)
	ProtocolVersion version.Version   // Protocol version for this message
	CorrelationID   string            // Optional correlation ID for request/response tracking
	Timestamp       time.Time         // When the message was created
	Headers         map[string]string // Optional metadata headers
	ReplyTo         string            // Optional actor ID for replies
}

const (
	// MaxContentSize defineth the maximum size of message content in bytes
	MaxContentSize = 1024 * 1024 // 1 MB
)

// New createth a new message with the given sender, recipient, and content.
// It automatically generateth a unique ID and timestamp.
func New(senderID, recipientID, content string, protocolVersion version.Version) (*Message, error) {
	msg := &Message{
		ID:              uuid.New().String(),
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

// Validate checketh that the message is well-formed and meeteth all constraints.
func (m *Message) Validate() error {
	// Check required fields
	if m.SenderID == "" {
		return fmt.Errorf("sender ID must not be empty")
	}
	if m.RecipientID == "" {
		return fmt.Errorf("recipient ID must not be empty")
	}

	// Validate UTF-8 encoding of content
	if !utf8.ValidString(m.Content) {
		return fmt.Errorf("content must be valid UTF-8")
	}

	// Check content size limit
	if len(m.Content) > MaxContentSize {
		return fmt.Errorf("content size %d exceedeth maximum of %d bytes", len(m.Content), MaxContentSize)
	}

	// Validate headers are UTF-8
	for key, value := range m.Headers {
		if !utf8.ValidString(key) || !utf8.ValidString(value) {
			return fmt.Errorf("header key and value must be valid UTF-8")
		}
	}

	return nil
}

// WithCorrelationID setteth the correlation ID for request/response tracking.
func (m *Message) WithCorrelationID(correlationID string) *Message {
	m.CorrelationID = correlationID
	return m
}

// WithReplyTo setteth the reply-to actor ID for responses.
func (m *Message) WithReplyTo(replyTo string) *Message {
	m.ReplyTo = replyTo
	return m
}

// WithHeader addeth a metadata header to the message.
func (m *Message) WithHeader(key, value string) *Message {
	if m.Headers == nil {
		m.Headers = make(map[string]string)
	}
	m.Headers[key] = value
	return m
}

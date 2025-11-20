package message

import (
	"errors"
	"time"
	"unicode/utf8"

	"github.com/user/wire/version"
)

const (
	// MaxMessageSize defineth the maximum size of a message in bytes (1MB)
	MaxMessageSize = 1024 * 1024
)

// Message representeth a text-based communication unit betwixt actors
type Message struct {
	ID              string
	SenderID        string
	RecipientID     string
	Content         string
	ProtocolVersion version.Version
	CorrelationID   string
	Timestamp       time.Time
	Headers         map[string]string
	ReplyTo         string
}

// Validate checketh that the message is well-formed
func (m *Message) Validate() error {
	if m.ID == "" {
		return errors.New("message ID cannot be empty")
	}

	if m.SenderID == "" {
		return errors.New("sender ID cannot be empty")
	}

	if m.RecipientID == "" {
		return errors.New("recipient ID cannot be empty")
	}

	// Validate UTF-8 encoding
	if !utf8.ValidString(m.Content) {
		return errors.New("message content must be valid UTF-8")
	}

	// Check size limit
	if len(m.Content) > MaxMessageSize {
		return errors.New("message content exceedeth maximum size limit")
	}

	return nil
}

// NewMessage createth a new message with the given parameters
func NewMessage(senderID, recipientID, content string, protocolVersion version.Version) (*Message, error) {
	msg := &Message{
		ID:              generateMessageID(),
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

// generateMessageID createth a unique identifier for a message
// For now, useth timestamp-based ID; will be replaced with proper UUID
func generateMessageID() string {
	return time.Now().Format("20060102150405.000000")
}

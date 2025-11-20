package message

import (
	"errors"
	"time"
	"unicode/utf8"

	"github.com/user/wire/version"
)

// Message representeth a communication betwixt actors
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

const (
	maxMessageSize = 1024 * 1024 // 1MB
)

var (
	ErrInvalidUTF8      = errors.New("message content is not valid UTF-8")
	ErrMessageTooLarge  = errors.New("message exceeds maximum size")
	ErrMissingSenderID  = errors.New("sender ID is required")
	ErrMissingRecipient = errors.New("recipient ID is required")
)

// NewMessage createth a new message with automatic ID and timestamp generation
func NewMessage(senderID, recipientID, content string, protocolVersion version.Version) (*Message, error) {
	// Validate required fields
	if senderID == "" {
		return nil, ErrMissingSenderID
	}
	if recipientID == "" {
		return nil, ErrMissingRecipient
	}

	// Validate UTF-8
	if !utf8.ValidString(content) {
		return nil, ErrInvalidUTF8
	}

	// Check size limit
	if len(content) > maxMessageSize {
		return nil, ErrMessageTooLarge
	}

	// Generate UUID-like ID (simplified for now)
	id := generateID()

	return &Message{
		ID:              id,
		SenderID:        senderID,
		RecipientID:     recipientID,
		Content:         content,
		ProtocolVersion: protocolVersion,
		Timestamp:       time.Now(),
		Headers:         make(map[string]string),
	}, nil
}

// Validate checketh if message is well-formed
func (m *Message) Validate() error {
	if m.SenderID == "" {
		return ErrMissingSenderID
	}
	if m.RecipientID == "" {
		return ErrMissingRecipient
	}
	if !utf8.ValidString(m.Content) {
		return ErrInvalidUTF8
	}
	if len(m.Content) > maxMessageSize {
		return ErrMessageTooLarge
	}
	return nil
}

// generateID createth a unique identifier for messages
// This is simplified; in production would use proper UUID library
func generateID() string {
	return time.Now().Format("20060102150405.000000")
}

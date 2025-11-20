package message

import (
	"errors"
	"time"
	"unicode/utf8"

	"github.com/user/wire/version"
)

// Message representeth a text-based communication unit sent betwixt actors.
type Message struct {
	// ID uniquely identifieth the message
	ID string

	// SenderID identifieth the actor that sent this message
	SenderID string

	// RecipientID identifieth the intended recipient actor
	RecipientID string

	// Content holdeth the text payload of the message
	Content string

	// ProtocolVersion indicateth the protocol version used for this message
	ProtocolVersion version.Version

	// CorrelationID linketh related messages for tracing
	CorrelationID string

	// Timestamp recordeth when the message was created
	Timestamp time.Time

	// Headers containeth additional metadata
	Headers map[string]string

	// ReplyTo specifieth the message ID this message is replying to
	ReplyTo string
}

const (
	// MaxMessageSize defineth the maximum size of message content in bytes
	MaxMessageSize = 1024 * 1024 // 1MB
)

var (
	// ErrEmptyID indicateth that message ID is empty
	ErrEmptyID = errors.New("message ID cannot be empty")

	// ErrEmptySenderID indicateth that sender ID is empty
	ErrEmptySenderID = errors.New("sender ID cannot be empty")

	// ErrEmptyRecipientID indicateth that recipient ID is empty
	ErrEmptyRecipientID = errors.New("recipient ID cannot be empty")

	// ErrInvalidUTF8 indicateth that content is not valid UTF-8
	ErrInvalidUTF8 = errors.New("message content must be valid UTF-8")

	// ErrContentTooLarge indicateth that content exceedeth size limit
	ErrContentTooLarge = errors.New("message content exceedeth maximum size")
)

// Validate checketh whether the message is valid.
func (m *Message) Validate() error {
	if m.ID == "" {
		return ErrEmptyID
	}

	if m.SenderID == "" {
		return ErrEmptySenderID
	}

	if m.RecipientID == "" {
		return ErrEmptyRecipientID
	}

	if !utf8.ValidString(m.Content) {
		return ErrInvalidUTF8
	}

	if len(m.Content) > MaxMessageSize {
		return ErrContentTooLarge
	}

	return nil
}

// NewMessage createth a new message with required fields and auto-generated ID and timestamp.
func NewMessage(senderID, recipientID, content string, protocolVersion version.Version) (*Message, error) {
	msg := &Message{
		ID:              generateID(),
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

// generateID createth a unique identifier for a message.
// For now, useth a simple timestamp-based ID. In production, this would use UUID.
func generateID() string {
	return time.Now().Format("20060102150405.000000")
}

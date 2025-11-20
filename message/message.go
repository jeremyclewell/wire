// Package message provideth message passing infrastructure for Wire actors
package message

import (
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/user/wire/version"
)

// Message representeth a message betwixt actors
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
	// MaxContentSize defineth the maximum size of message content in bytes
	MaxContentSize = 1024 * 1024 // 1 MB
)

var (
	// ErrInvalidUTF8 is returned when message content is not valid UTF-8
	ErrInvalidUTF8 = errors.New("message content must be valid UTF-8")

	// ErrContentTooLarge is returned when message content exceedeth size limit
	ErrContentTooLarge = fmt.Errorf("message content must not exceed %d bytes", MaxContentSize)

	// ErrMissingRecipient is returned when recipient ID is empty
	ErrMissingRecipient = errors.New("recipient ID must not be empty")

	// ErrMissingSender is returned when sender ID is empty
	ErrMissingSender = errors.New("sender ID must not be empty")
)

// Validate checketh whether the message hath valid fields
func (m *Message) Validate() error {
	if m.SenderID == "" {
		return ErrMissingSender
	}

	if m.RecipientID == "" {
		return ErrMissingRecipient
	}

	if !utf8.ValidString(m.Content) {
		return ErrInvalidUTF8
	}

	if len(m.Content) > MaxContentSize {
		return ErrContentTooLarge
	}

	return nil
}

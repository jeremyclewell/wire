package message

import (
	"strings"
	"testing"
	"time"

	"github.com/jeremyclewellclewell/wire/version"
)

func TestNewMessage(t *testing.T) {
	v := version.New(1, 0, 0)
	msg, err := New("actor1", "actor2", "test content", v)

	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	if msg.ID == "" {
		t.Error("New() created message with empty ID")
	}

	if msg.SenderID != "actor1" {
		t.Errorf("New() SenderID = %q, expected %q", msg.SenderID, "actor1")
	}

	if msg.RecipientID != "actor2" {
		t.Errorf("New() RecipientID = %q, expected %q", msg.RecipientID, "actor2")
	}

	if msg.Content != "test content" {
		t.Errorf("New() Content = %q, expected %q", msg.Content, "test content")
	}

	if msg.CorrelationID == "" {
		t.Error("New() created message with empty CorrelationID")
	}

	if msg.Timestamp.IsZero() {
		t.Error("New() created message with zero Timestamp")
	}

	if time.Since(msg.Timestamp) > time.Second {
		t.Error("New() created message with Timestamp too far in past")
	}

	if msg.Headers == nil {
		t.Error("New() created message with nil Headers")
	}
}

func TestMessageValidation(t *testing.T) {
	v := version.New(1, 0, 0)

	tests := []struct {
		name        string
		senderID    string
		recipientID string
		content     string
		expectError error
	}{
		{
			name:        "valid message",
			senderID:    "actor1",
			recipientID: "actor2",
			content:     "hello world",
			expectError: nil,
		},
		{
			name:        "empty sender",
			senderID:    "",
			recipientID: "actor2",
			content:     "hello",
			expectError: ErrMissingSender,
		},
		{
			name:        "empty recipient",
			senderID:    "actor1",
			recipientID: "",
			content:     "hello",
			expectError: ErrMissingRecipient,
		},
		{
			name:        "invalid UTF-8",
			senderID:    "actor1",
			recipientID: "actor2",
			content:     string([]byte{0xff, 0xfe, 0xfd}),
			expectError: ErrInvalidUTF8,
		},
		{
			name:        "empty content is valid",
			senderID:    "actor1",
			recipientID: "actor2",
			content:     "",
			expectError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := New(tt.senderID, tt.recipientID, tt.content, v)

			if tt.expectError == nil {
				if err != nil {
					t.Errorf("New() returned error %v, expected nil", err)
				}
				if msg == nil {
					t.Error("New() returned nil message when expecting valid message")
				}
			} else {
				if err != tt.expectError {
					t.Errorf("New() error = %v, expected %v", err, tt.expectError)
				}
				if msg != nil {
					t.Error("New() returned non-nil message when expecting error")
				}
			}
		})
	}
}

func TestMessageTooLarge(t *testing.T) {
	v := version.New(1, 0, 0)
	largeContent := strings.Repeat("a", MaxMessageSize+1)

	msg, err := New("actor1", "actor2", largeContent, v)

	if err != ErrMessageTooLarge {
		t.Errorf("New() with large content error = %v, expected %v", err, ErrMessageTooLarge)
	}

	if msg != nil {
		t.Error("New() returned non-nil message for content exceeding size limit")
	}
}

func TestMessageWithCorrelationID(t *testing.T) {
	v := version.New(1, 0, 0)
	msg, err := New("actor1", "actor2", "test", v)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	customCorrelationID := "custom-correlation-123"
	msg.WithCorrelationID(customCorrelationID)

	if msg.CorrelationID != customCorrelationID {
		t.Errorf("WithCorrelationID() set CorrelationID = %q, expected %q",
			msg.CorrelationID, customCorrelationID)
	}
}

func TestMessageWithReplyTo(t *testing.T) {
	v := version.New(1, 0, 0)
	msg, err := New("actor1", "actor2", "test", v)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	replyToID := "original-message-id"
	msg.WithReplyTo(replyToID)

	if msg.ReplyTo != replyToID {
		t.Errorf("WithReplyTo() set ReplyTo = %q, expected %q", msg.ReplyTo, replyToID)
	}
}

func TestMessageWithHeader(t *testing.T) {
	v := version.New(1, 0, 0)
	msg, err := New("actor1", "actor2", "test", v)
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	msg.WithHeader("key1", "value1").WithHeader("key2", "value2")

	if msg.Headers["key1"] != "value1" {
		t.Errorf("WithHeader() set Headers[key1] = %q, expected %q", msg.Headers["key1"], "value1")
	}

	if msg.Headers["key2"] != "value2" {
		t.Errorf("WithHeader() set Headers[key2] = %q, expected %q", msg.Headers["key2"], "value2")
	}
}

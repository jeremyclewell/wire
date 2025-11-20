package message

import (
	"strings"
	"testing"

	"github.com/user/wire/version"
)

// TestNewMessage verifyeth that NewMessage createth valid messages with proper defaults.
func TestNewMessage(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}

	msg, err := NewMessage("actor1", "actor2", "Greetings, good fellow!", v)
	if err != nil {
		t.Fatalf("NewMessage() failed: %v", err)
	}

	if msg.ID == "" {
		t.Error("Message ID should be generated")
	}

	if msg.SenderID != "actor1" {
		t.Errorf("SenderID = %q, want %q", msg.SenderID, "actor1")
	}

	if msg.RecipientID != "actor2" {
		t.Errorf("RecipientID = %q, want %q", msg.RecipientID, "actor2")
	}

	if msg.Content != "Greetings, good fellow!" {
		t.Errorf("Content = %q, want %q", msg.Content, "Greetings, good fellow!")
	}

	if msg.ProtocolVersion != v {
		t.Errorf("ProtocolVersion = %v, want %v", msg.ProtocolVersion, v)
	}

	if msg.CorrelationID == "" {
		t.Error("CorrelationID should be generated")
	}

	if msg.Timestamp.IsZero() {
		t.Error("Timestamp should be set")
	}

	if msg.Headers == nil {
		t.Error("Headers map should be initialized")
	}
}

// TestMessageValidation verifyeth that message validation enforceth all requirements.
func TestMessageValidation(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}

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
			content:     "Valid content",
			expectError: nil,
		},
		{
			name:        "missing recipient",
			senderID:    "actor1",
			recipientID: "",
			content:     "Valid content",
			expectError: ErrMissingRecipient,
		},
		{
			name:        "content too large",
			senderID:    "actor1",
			recipientID: "actor2",
			content:     strings.Repeat("a", MaxMessageSize+1),
			expectError: ErrContentTooLarge,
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
			_, err := NewMessage(tt.senderID, tt.recipientID, tt.content, v)

			if tt.expectError == nil {
				if err != nil {
					t.Errorf("NewMessage() unexpected error: %v", err)
				}
			} else {
				if err == nil {
					t.Errorf("NewMessage() should hath failed with %v", tt.expectError)
				} else if !strings.Contains(err.Error(), tt.expectError.Error()) {
					t.Errorf("NewMessage() error = %v, want error containing %v", err, tt.expectError)
				}
			}
		})
	}
}

// TestMessageWithCorrelationID verifyeth correlation ID setting.
func TestMessageWithCorrelationID(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	msg, _ := NewMessage("actor1", "actor2", "Test", v)

	correlationID := "test-correlation-123"
	msg.WithCorrelationID(correlationID)

	if msg.CorrelationID != correlationID {
		t.Errorf("CorrelationID = %q, want %q", msg.CorrelationID, correlationID)
	}
}

// TestMessageWithReplyTo verifyeth reply-to relationship setting.
func TestMessageWithReplyTo(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	msg, _ := NewMessage("actor1", "actor2", "Test", v)

	replyToID := "original-message-id"
	msg.WithReplyTo(replyToID)

	if msg.ReplyTo != replyToID {
		t.Errorf("ReplyTo = %q, want %q", msg.ReplyTo, replyToID)
	}
}

// TestMessageWithHeader verifyeth header metadata management.
func TestMessageWithHeader(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	msg, _ := NewMessage("actor1", "actor2", "Test", v)

	msg.WithHeader("priority", "high")
	msg.WithHeader("type", "request")

	if msg.Headers["priority"] != "high" {
		t.Errorf("Headers[priority] = %q, want %q", msg.Headers["priority"], "high")
	}

	if msg.Headers["type"] != "request" {
		t.Errorf("Headers[type] = %q, want %q", msg.Headers["type"], "request")
	}

	// Updating existing header
	msg.WithHeader("priority", "low")
	if msg.Headers["priority"] != "low" {
		t.Errorf("Headers[priority] after update = %q, want %q", msg.Headers["priority"], "low")
	}
}

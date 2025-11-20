package message

import (
	"strings"
	"testing"

	"github.com/user/wire/version"
)

func TestNewMessage(t *testing.T) {
	v := version.NewVersion(1, 0, 0)

	tests := []struct {
		name          string
		senderID      string
		recipientID   string
		content       string
		expectError   bool
		expectedError error
	}{
		{
			name:        "valid message",
			senderID:    "actor1",
			recipientID: "actor2",
			content:     "Hail, good fellow!",
			expectError: false,
		},
		{
			name:          "empty sender ID",
			senderID:      "",
			recipientID:   "actor2",
			content:       "test",
			expectError:   true,
			expectedError: ErrEmptySenderID,
		},
		{
			name:          "empty recipient ID",
			senderID:      "actor1",
			recipientID:   "",
			content:       "test",
			expectError:   true,
			expectedError: ErrEmptyRecipientID,
		},
		{
			name:        "empty content is valid",
			senderID:    "actor1",
			recipientID: "actor2",
			content:     "",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := NewMessage(tt.senderID, tt.recipientID, tt.content, v)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				if tt.expectedError != nil && err != tt.expectedError {
					t.Errorf("expected error %v, got %v", tt.expectedError, err)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if msg == nil {
					t.Errorf("expected message but got nil")
					return
				}
				if msg.ID == "" {
					t.Errorf("message ID should be auto-generated")
				}
				if msg.SenderID != tt.senderID {
					t.Errorf("expected senderID %v, got %v", tt.senderID, msg.SenderID)
				}
				if msg.RecipientID != tt.recipientID {
					t.Errorf("expected recipientID %v, got %v", tt.recipientID, msg.RecipientID)
				}
				if msg.Content != tt.content {
					t.Errorf("expected content %v, got %v", tt.content, msg.Content)
				}
				if msg.Timestamp.IsZero() {
					t.Errorf("timestamp should be auto-generated")
				}
				if msg.Headers == nil {
					t.Errorf("headers map should be initialized")
				}
			}
		})
	}
}

func TestMessageValidate(t *testing.T) {
	v := version.NewVersion(1, 0, 0)

	tests := []struct {
		name          string
		message       *Message
		expectError   bool
		expectedError error
	}{
		{
			name: "valid message",
			message: &Message{
				ID:              "test-id",
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         "test content",
				ProtocolVersion: v,
			},
			expectError: false,
		},
		{
			name: "empty ID",
			message: &Message{
				ID:          "",
				SenderID:    "actor1",
				RecipientID: "actor2",
				Content:     "test",
			},
			expectError:   true,
			expectedError: ErrEmptyID,
		},
		{
			name: "empty sender ID",
			message: &Message{
				ID:          "test-id",
				SenderID:    "",
				RecipientID: "actor2",
				Content:     "test",
			},
			expectError:   true,
			expectedError: ErrEmptySenderID,
		},
		{
			name: "empty recipient ID",
			message: &Message{
				ID:          "test-id",
				SenderID:    "actor1",
				RecipientID: "",
				Content:     "test",
			},
			expectError:   true,
			expectedError: ErrEmptyRecipientID,
		},
		{
			name: "invalid UTF-8",
			message: &Message{
				ID:          "test-id",
				SenderID:    "actor1",
				RecipientID: "actor2",
				Content:     string([]byte{0xff, 0xfe, 0xfd}),
			},
			expectError:   true,
			expectedError: ErrInvalidUTF8,
		},
		{
			name: "content too large",
			message: &Message{
				ID:          "test-id",
				SenderID:    "actor1",
				RecipientID: "actor2",
				Content:     strings.Repeat("a", MaxMessageSize+1),
			},
			expectError:   true,
			expectedError: ErrContentTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.message.Validate()

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				if tt.expectedError != nil && err != tt.expectedError {
					t.Errorf("expected error %v, got %v", tt.expectedError, err)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

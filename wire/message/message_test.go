package message

import (
	"strings"
	"testing"

	"github.com/user/wire/version"
)

func TestNewMessage(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}

	tests := []struct {
		name        string
		senderID    string
		recipientID string
		content     string
		wantErr     error
	}{
		{"Valid message", "actor1", "actor2", "hello", nil},
		{"Empty sender", "", "actor2", "hello", ErrMissingSenderID},
		{"Empty recipient", "actor1", "", "hello", ErrMissingRecipient},
		{"Invalid UTF-8", "actor1", "actor2", string([]byte{0xff, 0xfe, 0xfd}), ErrInvalidUTF8},
		{"Too large", "actor1", "actor2", strings.Repeat("a", maxMessageSize+1), ErrMessageTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := NewMessage(tt.senderID, tt.recipientID, tt.content, v)
			if err != tt.wantErr {
				t.Errorf("NewMessage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err == nil {
				if msg.ID == "" {
					t.Error("NewMessage() did not generate ID")
				}
				if msg.Timestamp.IsZero() {
					t.Error("NewMessage() did not set timestamp")
				}
				if msg.Headers == nil {
					t.Error("NewMessage() did not initialize headers")
				}
			}
		})
	}
}

func TestMessageValidate(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}

	tests := []struct {
		name    string
		message Message
		wantErr error
	}{
		{
			"Valid message",
			Message{
				ID:              "123",
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         "hello",
				ProtocolVersion: v,
			},
			nil,
		},
		{
			"Missing sender",
			Message{
				ID:              "123",
				RecipientID:     "actor2",
				Content:         "hello",
				ProtocolVersion: v,
			},
			ErrMissingSenderID,
		},
		{
			"Missing recipient",
			Message{
				ID:              "123",
				SenderID:        "actor1",
				Content:         "hello",
				ProtocolVersion: v,
			},
			ErrMissingRecipient,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.message.Validate(); err != tt.wantErr {
				t.Errorf("Message.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

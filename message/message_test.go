package message

import (
	"strings"
	"testing"
	"time"

	"github.com/user/wire/version"
)

func TestMessageValidation(t *testing.T) {
	tests := []struct {
		name    string
		message Message
		wantErr error
	}{
		{
			name: "valid message",
			message: Message{
				ID:              "msg-1",
				SenderID:        "actor-1",
				RecipientID:     "actor-2",
				Content:         "Greetings, good fellow!",
				ProtocolVersion: version.Version{Major: 1, Minor: 0, Build: 0},
				Timestamp:       time.Now(),
			},
			wantErr: nil,
		},
		{
			name: "missing sender",
			message: Message{
				ID:          "msg-1",
				SenderID:    "",
				RecipientID: "actor-2",
				Content:     "Hello",
			},
			wantErr: ErrMissingSender,
		},
		{
			name: "missing recipient",
			message: Message{
				ID:          "msg-1",
				SenderID:    "actor-1",
				RecipientID: "",
				Content:     "Hello",
			},
			wantErr: ErrMissingRecipient,
		},
		{
			name: "invalid UTF-8",
			message: Message{
				ID:          "msg-1",
				SenderID:    "actor-1",
				RecipientID: "actor-2",
				Content:     string([]byte{0xff, 0xfe, 0xfd}),
			},
			wantErr: ErrInvalidUTF8,
		},
		{
			name: "content too large",
			message: Message{
				ID:          "msg-1",
				SenderID:    "actor-1",
				RecipientID: "actor-2",
				Content:     strings.Repeat("a", MaxContentSize+1),
			},
			wantErr: ErrContentTooLarge,
		},
		{
			name: "valid message with headers",
			message: Message{
				ID:              "msg-1",
				SenderID:        "actor-1",
				RecipientID:     "actor-2",
				Content:         "Test",
				ProtocolVersion: version.Version{Major: 1, Minor: 0, Build: 0},
				Headers: map[string]string{
					"priority": "high",
					"type":     "request",
				},
				CorrelationID: "corr-123",
				Timestamp:     time.Now(),
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.message.Validate()
			if err != tt.wantErr {
				t.Errorf("Message.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMessageFields(t *testing.T) {
	now := time.Now()
	msg := Message{
		ID:              "msg-123",
		SenderID:        "sender-1",
		RecipientID:     "recipient-1",
		Content:         "Verily, a test message!",
		ProtocolVersion: version.Version{Major: 1, Minor: 2, Build: 3},
		CorrelationID:   "corr-456",
		Timestamp:       now,
		Headers: map[string]string{
			"custom": "value",
		},
		ReplyTo: "msg-122",
	}

	if msg.ID != "msg-123" {
		t.Errorf("ID = %v, want %v", msg.ID, "msg-123")
	}
	if msg.SenderID != "sender-1" {
		t.Errorf("SenderID = %v, want %v", msg.SenderID, "sender-1")
	}
	if msg.RecipientID != "recipient-1" {
		t.Errorf("RecipientID = %v, want %v", msg.RecipientID, "recipient-1")
	}
	if msg.Content != "Verily, a test message!" {
		t.Errorf("Content = %v, want %v", msg.Content, "Verily, a test message!")
	}
	if msg.CorrelationID != "corr-456" {
		t.Errorf("CorrelationID = %v, want %v", msg.CorrelationID, "corr-456")
	}
	if msg.ReplyTo != "msg-122" {
		t.Errorf("ReplyTo = %v, want %v", msg.ReplyTo, "msg-122")
	}
	if msg.Headers["custom"] != "value" {
		t.Errorf("Headers[custom] = %v, want %v", msg.Headers["custom"], "value")
	}
}

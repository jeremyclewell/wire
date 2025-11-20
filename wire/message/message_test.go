package message

import (
	"strings"
	"testing"

	"github.com/user/wire/version"
)

func TestNewMessage(t *testing.T) {
	v := version.NewVersion(1, 0, 0)

	tests := []struct {
		name        string
		senderID    string
		recipientID string
		content     string
		wantErr     bool
	}{
		{
			name:        "valid message",
			senderID:    "actor1",
			recipientID: "actor2",
			content:     "Hello, World!",
			wantErr:     false,
		},
		{
			name:        "empty sender ID",
			senderID:    "",
			recipientID: "actor2",
			content:     "Hello",
			wantErr:     true,
		},
		{
			name:        "empty recipient ID",
			senderID:    "actor1",
			recipientID: "",
			content:     "Hello",
			wantErr:     true,
		},
		{
			name:        "empty content is valid",
			senderID:    "actor1",
			recipientID: "actor2",
			content:     "",
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := NewMessage(tt.senderID, tt.recipientID, tt.content, v)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewMessage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if msg.SenderID != tt.senderID {
					t.Errorf("SenderID = %v, want %v", msg.SenderID, tt.senderID)
				}
				if msg.RecipientID != tt.recipientID {
					t.Errorf("RecipientID = %v, want %v", msg.RecipientID, tt.recipientID)
				}
				if msg.Content != tt.content {
					t.Errorf("Content = %v, want %v", msg.Content, tt.content)
				}
				if msg.ID == "" {
					t.Error("ID should be generated")
				}
				if msg.Headers == nil {
					t.Error("Headers should be initialized")
				}
			}
		})
	}
}

func TestMessage_Validate(t *testing.T) {
	v := version.NewVersion(1, 0, 0)

	tests := []struct {
		name    string
		message Message
		wantErr bool
	}{
		{
			name: "valid message",
			message: Message{
				ID:              "msg1",
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         "Hello",
				ProtocolVersion: v,
			},
			wantErr: false,
		},
		{
			name: "missing ID",
			message: Message{
				ID:              "",
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         "Hello",
				ProtocolVersion: v,
			},
			wantErr: true,
		},
		{
			name: "missing sender",
			message: Message{
				ID:              "msg1",
				SenderID:        "",
				RecipientID:     "actor2",
				Content:         "Hello",
				ProtocolVersion: v,
			},
			wantErr: true,
		},
		{
			name: "missing recipient",
			message: Message{
				ID:              "msg1",
				SenderID:        "actor1",
				RecipientID:     "",
				Content:         "Hello",
				ProtocolVersion: v,
			},
			wantErr: true,
		},
		{
			name: "content too large",
			message: Message{
				ID:              "msg1",
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         strings.Repeat("a", MaxMessageSize+1),
				ProtocolVersion: v,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.message.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Message.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMessage_UTF8Validation(t *testing.T) {
	v := version.NewVersion(1, 0, 0)

	// Valid UTF-8
	msg, err := NewMessage("actor1", "actor2", "Hello 世界", v)
	if err != nil {
		t.Errorf("Valid UTF-8 should not produce error: %v", err)
	}
	if msg == nil {
		t.Error("Message should be created for valid UTF-8")
	}

	// Invalid UTF-8 content
	invalidMsg := Message{
		ID:              "msg1",
		SenderID:        "actor1",
		RecipientID:     "actor2",
		Content:         string([]byte{0xff, 0xfe, 0xfd}),
		ProtocolVersion: v,
	}
	if err := invalidMsg.Validate(); err == nil {
		t.Error("Invalid UTF-8 should produce error")
	}
}

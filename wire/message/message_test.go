package message_test

import (
	"strings"
	"testing"
	"time"

	"github.com/jeremyclewell/wire/message"
	"github.com/jeremyclewell/wire/version"
)

func TestNew(t *testing.T) {
	v := version.New(1, 0, 0)

	tests := []struct {
		name            string
		senderID        string
		recipientID     string
		content         string
		protocolVersion version.Version
		wantErr         bool
	}{
		{
			name:            "valid message",
			senderID:        "actor1",
			recipientID:     "actor2",
			content:         "Hello, World!",
			protocolVersion: v,
			wantErr:         false,
		},
		{
			name:            "empty sender",
			senderID:        "",
			recipientID:     "actor2",
			content:         "test",
			protocolVersion: v,
			wantErr:         true,
		},
		{
			name:            "empty recipient",
			senderID:        "actor1",
			recipientID:     "",
			content:         "test",
			protocolVersion: v,
			wantErr:         true,
		},
		{
			name:            "empty content is valid",
			senderID:        "actor1",
			recipientID:     "actor2",
			content:         "",
			protocolVersion: v,
			wantErr:         false,
		},
		{
			name:            "content too large",
			senderID:        "actor1",
			recipientID:     "actor2",
			content:         strings.Repeat("a", message.MaxMessageSize+1),
			protocolVersion: v,
			wantErr:         true,
		},
		{
			name:            "invalid UTF-8",
			senderID:        "actor1",
			recipientID:     "actor2",
			content:         string([]byte{0xff, 0xfe, 0xfd}),
			protocolVersion: v,
			wantErr:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := message.New(tt.senderID, tt.recipientID, tt.content, tt.protocolVersion)
			if (err != nil) != tt.wantErr {
				t.Errorf("New() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if msg == nil {
					t.Fatal("New() returned nil message")
				}
				if msg.ID == "" {
					t.Error("New() message ID is empty")
				}
				if msg.SenderID != tt.senderID {
					t.Errorf("SenderID = %v, want %v", msg.SenderID, tt.senderID)
				}
				if msg.RecipientID != tt.recipientID {
					t.Errorf("RecipientID = %v, want %v", msg.RecipientID, tt.recipientID)
				}
				if msg.Content != tt.content {
					t.Errorf("Content = %v, want %v", msg.Content, tt.content)
				}
				if msg.ProtocolVersion != tt.protocolVersion {
					t.Errorf("ProtocolVersion = %v, want %v", msg.ProtocolVersion, tt.protocolVersion)
				}
				if msg.CorrelationID == "" {
					t.Error("CorrelationID should default to message ID")
				}
				if msg.Timestamp.IsZero() {
					t.Error("Timestamp should be set")
				}
				if msg.Headers == nil {
					t.Error("Headers map should be initialized")
				}
			}
		})
	}
}

func TestValidate(t *testing.T) {
	v := version.New(1, 0, 0)

	t.Run("valid message", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		if err := msg.Validate(); err != nil {
			t.Errorf("Validate() error = %v, want nil", err)
		}
	})

	t.Run("empty ID", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		msg.ID = ""
		if err := msg.Validate(); err == nil {
			t.Error("Validate() should fail for empty ID")
		}
	})

	t.Run("empty sender", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		msg.SenderID = ""
		if err := msg.Validate(); err == nil {
			t.Error("Validate() should fail for empty sender")
		}
	})

	t.Run("empty recipient", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		msg.RecipientID = ""
		if err := msg.Validate(); err == nil {
			t.Error("Validate() should fail for empty recipient")
		}
	})

	t.Run("zero timestamp", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		msg.Timestamp = time.Time{}
		if err := msg.Validate(); err == nil {
			t.Error("Validate() should fail for zero timestamp")
		}
	})

	t.Run("nil headers", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		msg.Headers = nil
		if err := msg.Validate(); err == nil {
			t.Error("Validate() should fail for nil headers")
		}
	})

	t.Run("invalid UTF-8 content", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		msg.Content = string([]byte{0xff, 0xfe})
		if err := msg.Validate(); err == nil {
			t.Error("Validate() should fail for invalid UTF-8 content")
		}
	})

	t.Run("content too large", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		msg.Content = strings.Repeat("a", message.MaxMessageSize+1)
		if err := msg.Validate(); err == nil {
			t.Error("Validate() should fail for oversized content")
		}
	})

	t.Run("invalid UTF-8 header key", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		msg.Headers[string([]byte{0xff})] = "value"
		if err := msg.Validate(); err == nil {
			t.Error("Validate() should fail for invalid UTF-8 header key")
		}
	})

	t.Run("invalid UTF-8 header value", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		msg.Headers["key"] = string([]byte{0xff})
		if err := msg.Validate(); err == nil {
			t.Error("Validate() should fail for invalid UTF-8 header value")
		}
	})

	t.Run("header value too large", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		msg.Headers["key"] = strings.Repeat("a", message.MaxHeaderSize+1)
		if err := msg.Validate(); err == nil {
			t.Error("Validate() should fail for oversized header value")
		}
	})
}

func TestSetHeader(t *testing.T) {
	v := version.New(1, 0, 0)

	tests := []struct {
		name    string
		key     string
		value   string
		wantErr bool
	}{
		{
			name:    "valid header",
			key:     "Content-Type",
			value:   "application/json",
			wantErr: false,
		},
		{
			name:    "empty value",
			key:     "key",
			value:   "",
			wantErr: false,
		},
		{
			name:    "invalid UTF-8 key",
			key:     string([]byte{0xff}),
			value:   "value",
			wantErr: true,
		},
		{
			name:    "invalid UTF-8 value",
			key:     "key",
			value:   string([]byte{0xff}),
			wantErr: true,
		},
		{
			name:    "value too large",
			key:     "key",
			value:   strings.Repeat("a", message.MaxHeaderSize+1),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, _ := message.New("actor1", "actor2", "content", v)
			err := msg.SetHeader(tt.key, tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("SetHeader() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				got := msg.GetHeader(tt.key)
				if got != tt.value {
					t.Errorf("GetHeader() = %v, want %v", got, tt.value)
				}
			}
		})
	}
}

func TestGetHeader(t *testing.T) {
	v := version.New(1, 0, 0)

	t.Run("existing header", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		msg.SetHeader("key", "value")
		got := msg.GetHeader("key")
		if got != "value" {
			t.Errorf("GetHeader() = %v, want %v", got, "value")
		}
	})

	t.Run("non-existent header", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		got := msg.GetHeader("nonexistent")
		if got != "" {
			t.Errorf("GetHeader() = %v, want empty string", got)
		}
	})

	t.Run("nil headers map", func(t *testing.T) {
		msg, _ := message.New("actor1", "actor2", "content", v)
		msg.Headers = nil
		got := msg.GetHeader("key")
		if got != "" {
			t.Errorf("GetHeader() with nil headers = %v, want empty string", got)
		}
	})
}

func TestReply(t *testing.T) {
	v := version.New(1, 0, 0)

	t.Run("valid reply", func(t *testing.T) {
		original, _ := message.New("actor1", "actor2", "original content", v)
		original.CorrelationID = "custom-correlation-id"

		reply, err := original.Reply("actor2", "reply content", v)
		if err != nil {
			t.Fatalf("Reply() error = %v", err)
		}

		if reply.SenderID != "actor2" {
			t.Errorf("Reply SenderID = %v, want actor2", reply.SenderID)
		}
		if reply.RecipientID != "actor1" {
			t.Errorf("Reply RecipientID = %v, want actor1", reply.RecipientID)
		}
		if reply.Content != "reply content" {
			t.Errorf("Reply Content = %v, want 'reply content'", reply.Content)
		}
		if reply.ReplyTo != original.ID {
			t.Errorf("Reply ReplyTo = %v, want %v", reply.ReplyTo, original.ID)
		}
		if reply.CorrelationID != original.CorrelationID {
			t.Errorf("Reply CorrelationID = %v, want %v", reply.CorrelationID, original.CorrelationID)
		}
	})

	t.Run("reply with invalid content", func(t *testing.T) {
		original, _ := message.New("actor1", "actor2", "content", v)
		_, err := original.Reply("actor2", string([]byte{0xff}), v)
		if err == nil {
			t.Error("Reply() should fail for invalid UTF-8 content")
		}
	})
}

func TestUniqueIDs(t *testing.T) {
	v := version.New(1, 0, 0)

	// Create multiple messages and ensure IDs are unique
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		msg, err := message.New("actor1", "actor2", "content", v)
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		if ids[msg.ID] {
			t.Errorf("Duplicate ID found: %s", msg.ID)
		}
		ids[msg.ID] = true
	}
}

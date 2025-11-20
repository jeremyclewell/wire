package message

import (
	"strings"
	"testing"

	"github.com/wire-framework/wire/version"
)

func TestNew(t *testing.T) {
	v := version.New(1, 0, 0)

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
			content:     "Hello, world!",
			wantErr:     false,
		},
		{
			name:        "empty content",
			senderID:    "actor1",
			recipientID: "actor2",
			content:     "",
			wantErr:     false,
		},
		{
			name:        "empty sender",
			senderID:    "",
			recipientID: "actor2",
			content:     "test",
			wantErr:     true,
		},
		{
			name:        "empty recipient",
			senderID:    "actor1",
			recipientID: "",
			content:     "test",
			wantErr:     true,
		},
		{
			name:        "content too large",
			senderID:    "actor1",
			recipientID: "actor2",
			content:     strings.Repeat("a", MaxMessageSize+1),
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := New(tt.senderID, tt.recipientID, tt.content, v)
			if (err != nil) != tt.wantErr {
				t.Errorf("New() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if msg == nil {
					t.Fatal("New() returned nil message without error")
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
				if !msg.ProtocolVersion.Equals(v) {
					t.Errorf("ProtocolVersion = %v, want %v", msg.ProtocolVersion, v)
				}
				if msg.CorrelationID == "" {
					t.Error("CorrelationID should be auto-generated")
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

func TestValidateContent(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name:    "valid ASCII",
			content: "Hello, world!",
			wantErr: false,
		},
		{
			name:    "valid UTF-8",
			content: "Hello, 世界! 🌍",
			wantErr: false,
		},
		{
			name:    "empty string",
			content: "",
			wantErr: false,
		},
		{
			name:    "max size",
			content: strings.Repeat("a", MaxMessageSize),
			wantErr: false,
		},
		{
			name:    "exceeds max size",
			content: strings.Repeat("a", MaxMessageSize+1),
			wantErr: true,
		},
		{
			name:    "invalid UTF-8",
			content: string([]byte{0xff, 0xfe, 0xfd}),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateContent(tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateContent() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMessage_WithCorrelationID(t *testing.T) {
	v := version.New(1, 0, 0)
	msg, err := New("actor1", "actor2", "test", v)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	correlationID := "test-correlation-id"
	msg.WithCorrelationID(correlationID)

	if msg.CorrelationID != correlationID {
		t.Errorf("CorrelationID = %v, want %v", msg.CorrelationID, correlationID)
	}
}

func TestMessage_WithReplyTo(t *testing.T) {
	v := version.New(1, 0, 0)
	msg, err := New("actor1", "actor2", "test", v)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	replyTo := "original-message-id"
	msg.WithReplyTo(replyTo)

	if msg.ReplyTo != replyTo {
		t.Errorf("ReplyTo = %v, want %v", msg.ReplyTo, replyTo)
	}
}

func TestMessage_WithHeader(t *testing.T) {
	v := version.New(1, 0, 0)
	msg, err := New("actor1", "actor2", "test", v)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	msg.WithHeader("key1", "value1")
	msg.WithHeader("key2", "value2")

	if val, ok := msg.GetHeader("key1"); !ok || val != "value1" {
		t.Errorf("GetHeader(key1) = %v, %v, want value1, true", val, ok)
	}

	if val, ok := msg.GetHeader("key2"); !ok || val != "value2" {
		t.Errorf("GetHeader(key2) = %v, %v, want value2, true", val, ok)
	}

	if _, ok := msg.GetHeader("nonexistent"); ok {
		t.Error("GetHeader(nonexistent) should return false")
	}
}

func TestMessage_GetHeader(t *testing.T) {
	v := version.New(1, 0, 0)
	msg, err := New("actor1", "actor2", "test", v)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	// Test getting header from empty map
	if _, ok := msg.GetHeader("key"); ok {
		t.Error("GetHeader should return false for non-existent key")
	}

	// Add header and test
	msg.WithHeader("test-key", "test-value")
	if val, ok := msg.GetHeader("test-key"); !ok || val != "test-value" {
		t.Errorf("GetHeader(test-key) = %v, %v, want test-value, true", val, ok)
	}
}

func TestMessage_Clone(t *testing.T) {
	v := version.New(1, 0, 0)
	original, err := New("actor1", "actor2", "test content", v)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	original.WithCorrelationID("correlation-123")
	original.WithReplyTo("reply-456")
	original.WithHeader("header1", "value1")
	original.WithHeader("header2", "value2")

	clone := original.Clone()

	// Verify all fields are copied
	if clone.ID != original.ID {
		t.Errorf("Clone ID = %v, want %v", clone.ID, original.ID)
	}
	if clone.SenderID != original.SenderID {
		t.Errorf("Clone SenderID = %v, want %v", clone.SenderID, original.SenderID)
	}
	if clone.RecipientID != original.RecipientID {
		t.Errorf("Clone RecipientID = %v, want %v", clone.RecipientID, original.RecipientID)
	}
	if clone.Content != original.Content {
		t.Errorf("Clone Content = %v, want %v", clone.Content, original.Content)
	}
	if !clone.ProtocolVersion.Equals(original.ProtocolVersion) {
		t.Errorf("Clone ProtocolVersion = %v, want %v", clone.ProtocolVersion, original.ProtocolVersion)
	}
	if clone.CorrelationID != original.CorrelationID {
		t.Errorf("Clone CorrelationID = %v, want %v", clone.CorrelationID, original.CorrelationID)
	}
	if clone.ReplyTo != original.ReplyTo {
		t.Errorf("Clone ReplyTo = %v, want %v", clone.ReplyTo, original.ReplyTo)
	}

	// Verify headers are deeply copied
	if len(clone.Headers) != len(original.Headers) {
		t.Errorf("Clone headers count = %v, want %v", len(clone.Headers), len(original.Headers))
	}
	for k, v := range original.Headers {
		if clone.Headers[k] != v {
			t.Errorf("Clone header[%v] = %v, want %v", k, clone.Headers[k], v)
		}
	}

	// Verify modifying clone doesn't affect original
	clone.WithHeader("header3", "value3")
	if _, ok := original.GetHeader("header3"); ok {
		t.Error("Modifying clone headers should not affect original")
	}
}

func TestMessage_ChainedMethods(t *testing.T) {
	v := version.New(1, 0, 0)
	msg, err := New("actor1", "actor2", "test", v)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	// Test method chaining
	msg.WithCorrelationID("corr-123").
		WithReplyTo("reply-456").
		WithHeader("h1", "v1").
		WithHeader("h2", "v2")

	if msg.CorrelationID != "corr-123" {
		t.Errorf("CorrelationID = %v, want corr-123", msg.CorrelationID)
	}
	if msg.ReplyTo != "reply-456" {
		t.Errorf("ReplyTo = %v, want reply-456", msg.ReplyTo)
	}
	if val, _ := msg.GetHeader("h1"); val != "v1" {
		t.Errorf("Header h1 = %v, want v1", val)
	}
	if val, _ := msg.GetHeader("h2"); val != "v2" {
		t.Errorf("Header h2 = %v, want v2", val)
	}
}

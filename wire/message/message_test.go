package message

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/user/wire/version"
)

// TestNewMessage testeth message creation.
func TestNewMessage(t *testing.T) {
	v := version.New(1, 0, 0)
	content := []byte("Greetings, good fellow!")

	msg, err := New("actor1", "actor2", content, v)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	// Verify ID is valid UUID
	if _, err := uuid.Parse(msg.ID); err != nil {
		t.Errorf("message ID is not a valid UUID: %v", err)
	}

	// Verify fields
	if msg.SenderID != "actor1" {
		t.Errorf("SenderID = %v, want actor1", msg.SenderID)
	}
	if msg.RecipientID != "actor2" {
		t.Errorf("RecipientID = %v, want actor2", msg.RecipientID)
	}
	if string(msg.Content) != string(content) {
		t.Errorf("Content = %v, want %v", string(msg.Content), string(content))
	}
	if !msg.ProtocolVersion.Equal(v) {
		t.Errorf("ProtocolVersion = %v, want %v", msg.ProtocolVersion, v)
	}
	if msg.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}
	if msg.Headers == nil {
		t.Error("Headers should be initialized")
	}
}

// TestValidate testeth message validation logic.
func TestValidate(t *testing.T) {
	v := version.New(1, 0, 0)

	tests := []struct {
		name      string
		msg       *Message
		shouldErr bool
	}{
		{
			name: "valid message",
			msg: &Message{
				ID:              uuid.New().String(),
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         []byte("valid content"),
				ProtocolVersion: v,
				Headers:         make(map[string]string),
			},
			shouldErr: false,
		},
		{
			name: "invalid UUID",
			msg: &Message{
				ID:              "not-a-uuid",
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         []byte("content"),
				ProtocolVersion: v,
			},
			shouldErr: true,
		},
		{
			name: "empty sender",
			msg: &Message{
				ID:              uuid.New().String(),
				SenderID:        "",
				RecipientID:     "actor2",
				Content:         []byte("content"),
				ProtocolVersion: v,
			},
			shouldErr: true,
		},
		{
			name: "empty recipient",
			msg: &Message{
				ID:              uuid.New().String(),
				SenderID:        "actor1",
				RecipientID:     "",
				Content:         []byte("content"),
				ProtocolVersion: v,
			},
			shouldErr: true,
		},
		{
			name: "content too large",
			msg: &Message{
				ID:              uuid.New().String(),
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         make([]byte, MaxContentSize+1),
				ProtocolVersion: v,
			},
			shouldErr: true,
		},
		{
			name: "invalid UTF-8",
			msg: &Message{
				ID:              uuid.New().String(),
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         []byte{0xff, 0xfe, 0xfd},
				ProtocolVersion: v,
			},
			shouldErr: true,
		},
		{
			name: "valid correlation ID",
			msg: &Message{
				ID:              uuid.New().String(),
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         []byte("content"),
				ProtocolVersion: v,
				CorrelationID:   uuid.New().String(),
			},
			shouldErr: false,
		},
		{
			name: "invalid correlation ID",
			msg: &Message{
				ID:              uuid.New().String(),
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         []byte("content"),
				ProtocolVersion: v,
				CorrelationID:   "not-a-uuid",
			},
			shouldErr: true,
		},
		{
			name: "valid reply-to",
			msg: &Message{
				ID:              uuid.New().String(),
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         []byte("content"),
				ProtocolVersion: v,
				ReplyTo:         uuid.New().String(),
			},
			shouldErr: false,
		},
		{
			name: "invalid reply-to",
			msg: &Message{
				ID:              uuid.New().String(),
				SenderID:        "actor1",
				RecipientID:     "actor2",
				Content:         []byte("content"),
				ProtocolVersion: v,
				ReplyTo:         "not-a-uuid",
			},
			shouldErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.msg.Validate()
			if (err != nil) != tt.shouldErr {
				t.Errorf("Validate() error = %v, shouldErr %v", err, tt.shouldErr)
			}
		})
	}
}

// TestWithMethods testeth fluent builder methods.
func TestWithMethods(t *testing.T) {
	v := version.New(1, 0, 0)
	correlationID := uuid.New().String()
	replyTo := uuid.New().String()

	msg, err := New("actor1", "actor2", []byte("content"), v)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	msg.WithCorrelationID(correlationID).
		WithReplyTo(replyTo).
		WithHeader("key1", "value1").
		WithHeader("key2", "value2")

	if msg.CorrelationID != correlationID {
		t.Errorf("CorrelationID = %v, want %v", msg.CorrelationID, correlationID)
	}
	if msg.ReplyTo != replyTo {
		t.Errorf("ReplyTo = %v, want %v", msg.ReplyTo, replyTo)
	}

	val, ok := msg.GetHeader("key1")
	if !ok {
		t.Error("GetHeader(key1) should exist")
	}
	if val != "value1" {
		t.Errorf("GetHeader(key1) = %v, want value1", val)
	}

	val, ok = msg.GetHeader("key2")
	if !ok {
		t.Error("GetHeader(key2) should exist")
	}
	if val != "value2" {
		t.Errorf("GetHeader(key2) = %v, want value2", val)
	}

	_, ok = msg.GetHeader("nonexistent")
	if ok {
		t.Error("GetHeader(nonexistent) should not exist")
	}
}

// TestMaxContentSize testeth that maximum content size is enforced.
func TestMaxContentSize(t *testing.T) {
	v := version.New(1, 0, 0)

	// Create content at exactly max size
	maxContent := strings.Repeat("a", MaxContentSize)
	msg, err := New("actor1", "actor2", []byte(maxContent), v)
	if err != nil {
		t.Errorf("New() with max size content failed: %v", err)
	}
	if msg == nil {
		t.Error("Message should be created with max size content")
	}

	// Create content over max size
	oversizedContent := strings.Repeat("a", MaxContentSize+1)
	msg, err = New("actor1", "actor2", []byte(oversizedContent), v)
	if err == nil {
		t.Error("New() should fail with oversized content")
	}
	if msg != nil {
		t.Error("Message should not be created with oversized content")
	}
}

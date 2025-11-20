package message

import (
	"strings"
	"testing"

	"github.com/user/wire/version"
)

func TestNew(t *testing.T) {
	v := version.New(1, 0, 0)

	t.Run("creates valid message", func(t *testing.T) {
		msg, err := New("actor1", "actor2", "test content", v)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if msg.ID == "" {
			t.Error("ID should be generated")
		}
		if msg.SenderID != "actor1" {
			t.Errorf("SenderID = %q, want %q", msg.SenderID, "actor1")
		}
		if msg.RecipientID != "actor2" {
			t.Errorf("RecipientID = %q, want %q", msg.RecipientID, "actor2")
		}
		if msg.Content != "test content" {
			t.Errorf("Content = %q, want %q", msg.Content, "test content")
		}
		if msg.Timestamp.IsZero() {
			t.Error("Timestamp should be set")
		}
		if msg.Headers == nil {
			t.Error("Headers should be initialized")
		}
	})

	t.Run("rejects empty sender", func(t *testing.T) {
		_, err := New("", "actor2", "content", v)
		if err == nil {
			t.Fatal("expected error for empty sender")
		}
	})

	t.Run("rejects empty recipient", func(t *testing.T) {
		_, err := New("actor1", "", "content", v)
		if err == nil {
			t.Fatal("expected error for empty recipient")
		}
	})
}

func TestValidate(t *testing.T) {
	v := version.New(1, 0, 0)

	t.Run("validates UTF-8 content", func(t *testing.T) {
		msg, _ := New("actor1", "actor2", "valid UTF-8: 日本語", v)
		if err := msg.Validate(); err != nil {
			t.Errorf("unexpected error for valid UTF-8: %v", err)
		}
	})

	t.Run("rejects invalid UTF-8", func(t *testing.T) {
		msg := &Message{
			SenderID:    "actor1",
			RecipientID: "actor2",
			Content:     string([]byte{0xff, 0xfe, 0xfd}),
		}
		if err := msg.Validate(); err == nil {
			t.Fatal("expected error for invalid UTF-8")
		}
	})

	t.Run("enforces size limit", func(t *testing.T) {
		largeContent := strings.Repeat("a", MaxContentSize+1)
		msg := &Message{
			SenderID:    "actor1",
			RecipientID: "actor2",
			Content:     largeContent,
		}
		if err := msg.Validate(); err == nil {
			t.Fatal("expected error for content exceeding size limit")
		}
	})
}

func TestMessageBuilders(t *testing.T) {
	v := version.New(1, 0, 0)

	t.Run("WithCorrelationID", func(t *testing.T) {
		msg, _ := New("actor1", "actor2", "content", v)
		msg.WithCorrelationID("corr-123")

		if msg.CorrelationID != "corr-123" {
			t.Errorf("CorrelationID = %q, want %q", msg.CorrelationID, "corr-123")
		}
	})

	t.Run("WithReplyTo", func(t *testing.T) {
		msg, _ := New("actor1", "actor2", "content", v)
		msg.WithReplyTo("actor3")

		if msg.ReplyTo != "actor3" {
			t.Errorf("ReplyTo = %q, want %q", msg.ReplyTo, "actor3")
		}
	})

	t.Run("WithHeader", func(t *testing.T) {
		msg, _ := New("actor1", "actor2", "content", v)
		msg.WithHeader("key1", "value1")
		msg.WithHeader("key2", "value2")

		if msg.Headers["key1"] != "value1" {
			t.Errorf("Headers[key1] = %q, want %q", msg.Headers["key1"], "value1")
		}
		if msg.Headers["key2"] != "value2" {
			t.Errorf("Headers[key2] = %q, want %q", msg.Headers["key2"], "value2")
		}
	})

	t.Run("method chaining", func(t *testing.T) {
		msg, _ := New("actor1", "actor2", "content", v)
		msg.WithCorrelationID("corr-123").
			WithReplyTo("actor3").
			WithHeader("key", "value")

		if msg.CorrelationID != "corr-123" {
			t.Error("CorrelationID not set")
		}
		if msg.ReplyTo != "actor3" {
			t.Error("ReplyTo not set")
		}
		if msg.Headers["key"] != "value" {
			t.Error("Header not set")
		}
	})
}

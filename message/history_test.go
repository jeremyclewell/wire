package message

import (
	"testing"
	"time"

	"github.com/user/wire/version"
)

func TestNewHistory(t *testing.T) {
	h := NewHistory()

	if h == nil {
		t.Fatal("NewHistory() returned nil")
	}

	if h.messages == nil {
		t.Error("History.messages should not be nil")
	}
}

func TestHistoryAdd(t *testing.T) {
	h := NewHistory()

	msg := Message{
		ID:              "msg-1",
		SenderID:        "sender",
		RecipientID:     "recipient",
		Content:         "Test",
		ProtocolVersion: version.Version{Major: 1, Minor: 0, Build: 0},
		Timestamp:       time.Now(),
	}

	h.Add(msg)

	history := h.GetHistory()
	if len(history) != 1 {
		t.Errorf("History length = %v, want 1", len(history))
	}

	if history[0].ID != msg.ID {
		t.Errorf("History[0].ID = %v, want %v", history[0].ID, msg.ID)
	}
}

func TestHistoryChronologicalOrder(t *testing.T) {
	h := NewHistory()

	// Add messages out of order
	now := time.Now()
	messages := []Message{
		{
			ID:          "msg-3",
			SenderID:    "sender",
			RecipientID: "recipient",
			Content:     "Third",
			Timestamp:   now.Add(2 * time.Second),
		},
		{
			ID:          "msg-1",
			SenderID:    "sender",
			RecipientID: "recipient",
			Content:     "First",
			Timestamp:   now,
		},
		{
			ID:          "msg-2",
			SenderID:    "sender",
			RecipientID: "recipient",
			Content:     "Second",
			Timestamp:   now.Add(1 * time.Second),
		},
	}

	for _, msg := range messages {
		h.Add(msg)
	}

	history := h.GetHistory()

	if len(history) != 3 {
		t.Fatalf("History length = %v, want 3", len(history))
	}

	// Verify chronological order
	if history[0].ID != "msg-1" {
		t.Errorf("History[0].ID = %v, want msg-1", history[0].ID)
	}
	if history[1].ID != "msg-2" {
		t.Errorf("History[1].ID = %v, want msg-2", history[1].ID)
	}
	if history[2].ID != "msg-3" {
		t.Errorf("History[2].ID = %v, want msg-3", history[2].ID)
	}
}

func TestHistoryForActor(t *testing.T) {
	h := NewHistory()

	now := time.Now()

	// Add messages involving actor-1
	h.Add(Message{
		ID:          "msg-1",
		SenderID:    "actor-1",
		RecipientID: "actor-2",
		Content:     "From 1 to 2",
		Timestamp:   now,
	})

	h.Add(Message{
		ID:          "msg-2",
		SenderID:    "actor-2",
		RecipientID: "actor-1",
		Content:     "From 2 to 1",
		Timestamp:   now.Add(1 * time.Second),
	})

	h.Add(Message{
		ID:          "msg-3",
		SenderID:    "actor-2",
		RecipientID: "actor-3",
		Content:     "From 2 to 3",
		Timestamp:   now.Add(2 * time.Second),
	})

	// Get history for actor-1
	history := h.GetHistoryForActor("actor-1")

	if len(history) != 2 {
		t.Errorf("History for actor-1 length = %v, want 2", len(history))
	}

	// Verify both messages involve actor-1
	for _, msg := range history {
		if msg.SenderID != "actor-1" && msg.RecipientID != "actor-1" {
			t.Errorf("Message %v does not involve actor-1", msg.ID)
		}
	}
}

func TestHistoryClear(t *testing.T) {
	h := NewHistory()

	h.Add(Message{
		ID:          "msg-1",
		SenderID:    "sender",
		RecipientID: "recipient",
		Content:     "Test",
		Timestamp:   time.Now(),
	})

	h.Clear()

	history := h.GetHistory()
	if len(history) != 0 {
		t.Errorf("History after Clear() length = %v, want 0", len(history))
	}
}

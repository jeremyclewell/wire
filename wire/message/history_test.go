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
		t.Error("NewHistory() did not initialize messages")
	}
}

func TestHistoryAdd(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	h := NewHistory()

	msg, _ := NewMessage("sender", "receiver", "test", v)
	h.Add(msg)

	if h.Count() != 1 {
		t.Errorf("Count() = %d, want 1", h.Count())
	}
}

func TestGetHistoryChronological(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	h := NewHistory()

	// Add messages with explicit timestamps
	msg1, _ := NewMessage("sender", "receiver", "first", v)
	msg1.Timestamp = time.Now()

	time.Sleep(10 * time.Millisecond) // Ensure different timestamps

	msg2, _ := NewMessage("sender", "receiver", "second", v)
	msg2.Timestamp = time.Now()

	time.Sleep(10 * time.Millisecond)

	msg3, _ := NewMessage("sender", "receiver", "third", v)
	msg3.Timestamp = time.Now()

	// Add in non-chronological order
	h.Add(msg2)
	h.Add(msg1)
	h.Add(msg3)

	// Get history should return in chronological order
	history := h.GetHistory()

	if len(history) != 3 {
		t.Errorf("GetHistory() returned %d messages, want 3", len(history))
	}

	if history[0].Content != "first" {
		t.Errorf("first message content = %v, want 'first'", history[0].Content)
	}

	if history[1].Content != "second" {
		t.Errorf("second message content = %v, want 'second'", history[1].Content)
	}

	if history[2].Content != "third" {
		t.Errorf("third message content = %v, want 'third'", history[2].Content)
	}
}

func TestGetHistoryForActor(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	h := NewHistory()

	msg1, _ := NewMessage("actor1", "actor2", "msg1", v)
	msg2, _ := NewMessage("actor2", "actor3", "msg2", v)
	msg3, _ := NewMessage("actor3", "actor1", "msg3", v)

	h.Add(msg1)
	h.Add(msg2)
	h.Add(msg3)

	// Get history for actor1 (sent msg1, received msg3)
	history := h.GetHistoryForActor("actor1")

	if len(history) != 2 {
		t.Errorf("GetHistoryForActor() returned %d messages, want 2", len(history))
	}
}

func TestGetSentBy(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	h := NewHistory()

	msg1, _ := NewMessage("actor1", "actor2", "msg1", v)
	msg2, _ := NewMessage("actor1", "actor3", "msg2", v)
	msg3, _ := NewMessage("actor2", "actor1", "msg3", v)

	h.Add(msg1)
	h.Add(msg2)
	h.Add(msg3)

	// Get messages sent by actor1
	sent := h.GetSentBy("actor1")

	if len(sent) != 2 {
		t.Errorf("GetSentBy() returned %d messages, want 2", len(sent))
	}

	for _, msg := range sent {
		if msg.SenderID != "actor1" {
			t.Errorf("GetSentBy() returned message from %v", msg.SenderID)
		}
	}
}

func TestGetReceivedBy(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	h := NewHistory()

	msg1, _ := NewMessage("actor1", "actor2", "msg1", v)
	msg2, _ := NewMessage("actor3", "actor2", "msg2", v)
	msg3, _ := NewMessage("actor2", "actor1", "msg3", v)

	h.Add(msg1)
	h.Add(msg2)
	h.Add(msg3)

	// Get messages received by actor2
	received := h.GetReceivedBy("actor2")

	if len(received) != 2 {
		t.Errorf("GetReceivedBy() returned %d messages, want 2", len(received))
	}

	for _, msg := range received {
		if msg.RecipientID != "actor2" {
			t.Errorf("GetReceivedBy() returned message to %v", msg.RecipientID)
		}
	}
}

func TestHistoryClear(t *testing.T) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	h := NewHistory()

	msg, _ := NewMessage("sender", "receiver", "test", v)
	h.Add(msg)

	if h.Count() != 1 {
		t.Errorf("Count() before clear = %d, want 1", h.Count())
	}

	h.Clear()

	if h.Count() != 0 {
		t.Errorf("Count() after clear = %d, want 0", h.Count())
	}
}

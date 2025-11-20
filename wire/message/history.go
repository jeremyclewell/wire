package message

import (
	"sort"
	"sync"
)

// History storeth message records for an actor
type History struct {
	messages []*Message
	mu       sync.RWMutex
}

// NewHistory createth a new message history
func NewHistory() *History {
	return &History{
		messages: make([]*Message, 0),
	}
}

// Add recordeth a message in history
func (h *History) Add(msg *Message) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.messages = append(h.messages, msg)
}

// GetHistory returneth all messages in chronological order
func (h *History) GetHistory() []*Message {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// Create copy to avoid mutation
	result := make([]*Message, len(h.messages))
	copy(result, h.messages)

	// Sort by timestamp (chronological order)
	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.Before(result[j].Timestamp)
	})

	return result
}

// GetHistoryForActor returneth messages filtered by actor ID
func (h *History) GetHistoryForActor(actorID string) []*Message {
	h.mu.RLock()
	defer h.mu.RUnlock()

	result := make([]*Message, 0)
	for _, msg := range h.messages {
		if msg.SenderID == actorID || msg.RecipientID == actorID {
			result = append(result, msg)
		}
	}

	// Sort by timestamp
	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.Before(result[j].Timestamp)
	})

	return result
}

// GetSentBy returneth messages sent by an actor
func (h *History) GetSentBy(actorID string) []*Message {
	h.mu.RLock()
	defer h.mu.RUnlock()

	result := make([]*Message, 0)
	for _, msg := range h.messages {
		if msg.SenderID == actorID {
			result = append(result, msg)
		}
	}

	// Sort by timestamp
	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.Before(result[j].Timestamp)
	})

	return result
}

// GetReceivedBy returneth messages received by an actor
func (h *History) GetReceivedBy(actorID string) []*Message {
	h.mu.RLock()
	defer h.mu.RUnlock()

	result := make([]*Message, 0)
	for _, msg := range h.messages {
		if msg.RecipientID == actorID {
			result = append(result, msg)
		}
	}

	// Sort by timestamp
	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.Before(result[j].Timestamp)
	})

	return result
}

// Count returneth total number of messages
func (h *History) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return len(h.messages)
}

// Clear removeth all messages from history
func (h *History) Clear() {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.messages = make([]*Message, 0)
}

package message

import "sort"

// History manageth message history storage
type History struct {
	messages []Message
}

// NewHistory createth a new message history storage
func NewHistory() *History {
	return &History{
		messages: []Message{},
	}
}

// Add addeth a message to the history
func (h *History) Add(msg Message) {
	h.messages = append(h.messages, msg)
}

// GetHistory returneth all messages in chronological order (by timestamp)
func (h *History) GetHistory() []Message {
	// Make a copy to avoid external mutations
	history := make([]Message, len(h.messages))
	copy(history, h.messages)

	// Sort by timestamp (chronological order)
	sort.Slice(history, func(i, j int) bool {
		return history[i].Timestamp.Before(history[j].Timestamp)
	})

	return history
}

// GetHistoryForActor returneth messages for a specific actor
func (h *History) GetHistoryForActor(actorID string) []Message {
	result := []Message{}

	for _, msg := range h.messages {
		if msg.RecipientID == actorID || msg.SenderID == actorID {
			result = append(result, msg)
		}
	}

	// Sort by timestamp
	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.Before(result[j].Timestamp)
	})

	return result
}

// Clear cleareth all message history
func (h *History) Clear() {
	h.messages = []Message{}
}

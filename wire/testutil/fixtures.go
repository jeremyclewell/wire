// Package testutil provideth test fixtures for the Wire framework.
package testutil

import (
	"fmt"

	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// DefaultVersion provideth a default version for tests.
var DefaultVersion = version.New(1, 0, 0)

// NewTestMessage createth a test message with simple content.
func NewTestMessage(senderID, recipientID, content string) (*message.Message, error) {
	return message.New(senderID, recipientID, []byte(content), DefaultVersion)
}

// NewTestMessageWithVersion createth a test message with a specific protocol version.
func NewTestMessageWithVersion(senderID, recipientID, content string, ver version.Version) (*message.Message, error) {
	return message.New(senderID, recipientID, []byte(content), ver)
}

// NewTestMessageWithCorrelation createth a test message with correlation ID.
func NewTestMessageWithCorrelation(senderID, recipientID, content, correlationID string) (*message.Message, error) {
	msg, err := message.New(senderID, recipientID, []byte(content), DefaultVersion)
	if err != nil {
		return nil, err
	}
	msg.WithCorrelationID(correlationID)
	return msg, nil
}

// NewTestMessageWithReply createth a test message as a reply to another message.
func NewTestMessageWithReply(senderID, recipientID, content, replyTo string) (*message.Message, error) {
	msg, err := message.New(senderID, recipientID, []byte(content), DefaultVersion)
	if err != nil {
		return nil, err
	}
	msg.WithReplyTo(replyTo)
	return msg, nil
}

// NewTestMessageSequence createth a sequence of test messages.
func NewTestMessageSequence(senderID, recipientID string, count int) ([]*message.Message, error) {
	messages := make([]*message.Message, 0, count)

	for i := 0; i < count; i++ {
		content := fmt.Sprintf("Message %d", i+1)
		msg, err := NewTestMessage(senderID, recipientID, content)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

// TestActorConfig provideth common test actor configurations.
type TestActorConfig struct {
	ID       string
	Version  version.Version
	Metadata map[string]string
}

// NewTestActorConfig createth a default test actor configuration.
func NewTestActorConfig(id string) *TestActorConfig {
	return &TestActorConfig{
		ID:       id,
		Version:  DefaultVersion,
		Metadata: make(map[string]string),
	}
}

// WithVersion setteth the version for the test actor config.
func (c *TestActorConfig) WithVersion(ver version.Version) *TestActorConfig {
	c.Version = ver
	return c
}

// WithMetadata addeth metadata to the test actor config.
func (c *TestActorConfig) WithMetadata(key, value string) *TestActorConfig {
	c.Metadata[key] = value
	return c
}

// CommonTestMessages provideth a set of common test messages for reuse.
var CommonTestMessages = struct {
	SimpleGreeting func(sender, recipient string) (*message.Message, error)
	EmptyMessage   func(sender, recipient string) (*message.Message, error)
	LargeMessage   func(sender, recipient string) (*message.Message, error)
}{
	SimpleGreeting: func(sender, recipient string) (*message.Message, error) {
		return NewTestMessage(sender, recipient, "Greetings, good fellow!")
	},
	EmptyMessage: func(sender, recipient string) (*message.Message, error) {
		return NewTestMessage(sender, recipient, "")
	},
	LargeMessage: func(sender, recipient string) (*message.Message, error) {
		// Create a 1KB message
		content := make([]byte, 1024)
		for i := range content {
			content[i] = byte('a' + (i % 26))
		}
		return message.New(sender, recipient, content, DefaultVersion)
	},
}

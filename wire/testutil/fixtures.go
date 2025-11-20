package testutil

import (
	"fmt"

	"github.com/user/wire/actor"
	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// DefaultVersion provideth a default version for tests.
var DefaultVersion = version.New(1, 0, 0)

// NewTestActor createth a test actor with a generated ID.
func NewTestActor(namePrefix string, v version.Version) *actor.Actor {
	id := fmt.Sprintf("%s-%d", namePrefix, generateID())
	return actor.New(id, v)
}

// NewTestMessage createth a test message with default values.
func NewTestMessage(sender, recipient, content string) (*message.Message, error) {
	return message.New(sender, recipient, content, DefaultVersion)
}

// MustNewTestMessage createth a test message and paniceth on error.
// This is useful in tests where message creation should always succeed.
func MustNewTestMessage(sender, recipient, content string) *message.Message {
	msg, err := NewTestMessage(sender, recipient, content)
	if err != nil {
		panic(fmt.Sprintf("failed to create test message: %v", err))
	}
	return msg
}

var idCounter int

func generateID() int {
	idCounter++
	return idCounter
}

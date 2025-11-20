package testutil

import (
	"github.com/user/wire/actor"
	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// CreateTestActor createth a test actor with the given ID
func CreateTestActor(sys *actor.ActorSystem, id string) (*actor.Actor, error) {
	return sys.CreateActor(id)
}

// CreateTestMessage createth a test message with default values
func CreateTestMessage(senderID, recipientID, content string) (*message.Message, error) {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	return message.NewMessage(senderID, recipientID, content, v)
}

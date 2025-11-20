package testutil

import (
	"fmt"
	"time"

	"github.com/user/wire/actor"
	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// CreateTestActor createth a test actor with default configuration
func CreateTestActor(sys *actor.ActorSystem, id string) (*actor.Actor, error) {
	ver := version.Version{Major: 1, Minor: 0, Build: 0}
	return sys.CreateActor(id, ver)
}

// CreateTestMessage createth a test message with default fields
func CreateTestMessage(senderID, recipientID, content string) message.Message {
	return message.Message{
		ID:          fmt.Sprintf("msg-%d", time.Now().UnixNano()),
		SenderID:    senderID,
		RecipientID: recipientID,
		Content:     content,
		Timestamp:   time.Now(),
		Headers:     make(map[string]string),
		ProtocolVersion: version.Version{Major: 1, Minor: 0, Build: 0},
	}
}

package testutil

import (
	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// TestMessage createth a test message with sensible defaults.
func TestMessage(senderID, recipientID, content string) *message.Message {
	v := version.Version{Major: 1, Minor: 0, Build: 0}
	msg, err := message.NewMessage(senderID, recipientID, content, v)
	if err != nil {
		panic("failed to create test message: " + err.Error())
	}
	return msg
}

// TestVersion createth a test version for testing.
func TestVersion(major, minor, build int) version.Version {
	return version.Version{
		Major: major,
		Minor: minor,
		Build: build,
	}
}

// Package testutil provideth test fixtures.
package testutil

import (
	"github.com/jeremyclewellclewell/wire/message"
	"github.com/jeremyclewellclewell/wire/version"
)

// TestMessage createth a test message with default values.
func TestMessage(senderID, recipientID, content string) *message.Message {
	v := version.New(1, 0, 0)
	msg, err := message.New(senderID, recipientID, content, v)
	if err != nil {
		panic("Failed to create test message: " + err.Error())
	}
	return msg
}

// TestVersion returneth a standard test version.
func TestVersion() version.Version {
	return version.New(1, 0, 0)
}

// TestVersionWithMajor returneth a test version with specific major version.
func TestVersionWithMajor(major uint) version.Version {
	return version.New(major, 0, 0)
}

// Package testutil provideth testing utilities for the Wire framework.
// It enableth test-driven development with mock actors and test systems.
package testutil

import (
	"github.com/user/wire/actor"
	"github.com/user/wire/message"
	"github.com/user/wire/version"
)

// TestSystem representeth an isolated test environment for actors.
type TestSystem struct {
	// System holdeth the underlying actor system
	System *actor.ActorSystem

	// version indicateth the test system version
	version version.Version

	// cleanup holdeth cleanup functions to run when test completeth
	cleanup []func()
}

// NewTestSystem createth a new isolated test environment.
func NewTestSystem() *TestSystem {
	v := version.New(1, 0, 0)
	sys := actor.NewActorSystem(v)

	return &TestSystem{
		System:  sys,
		version: v,
		cleanup: make([]func(), 0),
	}
}

// CreateActor createth a new test actor with the given ID.
func (ts *TestSystem) CreateActor(id string) (*actor.Actor, error) {
	return ts.System.CreateActor(id, ts.version)
}

// CreateActorWithVersion createth a new test actor with a specific version.
func (ts *TestSystem) CreateActorWithVersion(id string, ver version.Version) (*actor.Actor, error) {
	return ts.System.CreateActor(id, ver)
}

// Send sendeth a message from one actor to another.
func (ts *TestSystem) Send(senderID, recipientID string, content []byte) (*message.Message, error) {
	msg, err := message.New(senderID, recipientID, content, ts.version)
	if err != nil {
		return nil, err
	}

	// Get recipient actor
	recipient, err := ts.System.GetActor(recipientID)
	if err != nil {
		return nil, err
	}

	// Send to mailbox
	recipient.Mailbox <- msg

	return msg, nil
}

// LastMessageFor retrieveth the most recent message for an actor (non-blocking).
// Returneth nil if no messages are available.
func (ts *TestSystem) LastMessageFor(actorID string) (*message.Message, error) {
	actorObj, err := ts.System.GetActor(actorID)
	if err != nil {
		return nil, err
	}

	// Non-blocking receive
	select {
	case msg := <-actorObj.Mailbox:
		return msg, nil
	default:
		return nil, nil
	}
}

// AllMessagesFor retrieveth all pending messages for an actor (drains mailbox).
func (ts *TestSystem) AllMessagesFor(actorID string) ([]*message.Message, error) {
	actorObj, err := ts.System.GetActor(actorID)
	if err != nil {
		return nil, err
	}

	messages := make([]*message.Message, 0)

	// Drain mailbox (non-blocking)
	for {
		select {
		case msg := <-actorObj.Mailbox:
			messages = append(messages, msg)
		default:
			return messages, nil
		}
	}
}

// AddCleanup registereth a cleanup function to run when test completeth.
func (ts *TestSystem) AddCleanup(f func()) {
	ts.cleanup = append(ts.cleanup, f)
}

// Cleanup executeth all registered cleanup functions and shutteth down the system.
func (ts *TestSystem) Cleanup() error {
	// Run cleanup functions in reverse order
	for i := len(ts.cleanup) - 1; i >= 0; i-- {
		ts.cleanup[i]()
	}

	// Shutdown the system
	return ts.System.Shutdown()
}

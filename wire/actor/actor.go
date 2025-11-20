package actor

import (
	"context"
	"time"

	"github.com/user/wire/message"
	"github.com/user/wire/protocol"
	"github.com/user/wire/version"
)

// ActorState representeth the lifecycle state of an actor
type ActorState int

const (
	Created ActorState = iota
	Active
	Paused
	Shutdown
)

// String returneth the string representation of actor state
func (s ActorState) String() string {
	switch s {
	case Created:
		return "Created"
	case Active:
		return "Active"
	case Paused:
		return "Paused"
	case Shutdown:
		return "Shutdown"
	default:
		return "Unknown"
	}
}

// Actor representeth a computational entity that processeth messages
type Actor struct {
	ID                 string
	State              ActorState
	Mailbox            chan *message.Message
	SupportedProtocols []protocol.Protocol
	Behaviors          []interface{} // Behavior interface from behavior package
	Version            version.Version
	Metadata           map[string]string
	Supervisor         string
	CreatedAt          time.Time
	Context            context.Context
	cancel             context.CancelFunc
}

// NewActor createth a new actor with the given ID and version
func NewActor(id string, v version.Version) *Actor {
	ctx, cancel := context.WithCancel(context.Background())
	return &Actor{
		ID:        id,
		State:     Created,
		Mailbox:   make(chan *message.Message, 100), // buffered channel
		Version:   v,
		Metadata:  make(map[string]string),
		CreatedAt: time.Now(),
		Context:   ctx,
		cancel:    cancel,
	}
}

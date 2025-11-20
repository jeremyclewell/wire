package testutil

import (
	"github.com/user/wire/actor"
	"github.com/user/wire/message"
	"github.com/user/wire/protocol"
	"github.com/user/wire/version"
)

// Common test fixtures and constants

var (
	// DefaultVersion is the default version used in tests
	DefaultVersion = version.NewVersion(1, 0, 0)

	// TestProtocolName is the standard test protocol name
	TestProtocolName = "test-protocol"

	// AlternateVersion is an alternate version for testing compatibility
	AlternateVersion = version.NewVersion(1, 1, 0)

	// IncompatibleVersion is a version incompatible with DefaultVersion
	IncompatibleVersion = version.NewVersion(2, 0, 0)
)

// CreateTestActor createth a test actor with default settings.
func CreateTestActor(id string) *actor.Actor {
	return actor.NewActor(id, DefaultVersion)
}

// CreateTestProtocol createth a test protocol with default settings.
func CreateTestProtocol() protocol.Protocol {
	p := protocol.NewProtocol(TestProtocolName, DefaultVersion)
	p.Capabilities = []string{"text", "json"}
	p.FormatRules["encoding"] = "UTF-8"
	p.FormatRules["max_size"] = "1MB"
	return p
}

// CreateTestProtocolWithVersion createth a test protocol with a specific version.
func CreateTestProtocolWithVersion(ver version.Version) protocol.Protocol {
	p := protocol.NewProtocol(TestProtocolName, ver)
	p.Capabilities = []string{"text", "json"}
	p.FormatRules["encoding"] = "UTF-8"
	return p
}

// CreateSimpleMessage createth a simple test message.
func CreateSimpleMessage(from, to, content string) *message.Message {
	msg, err := message.NewMessage(from, to, content, DefaultVersion)
	if err != nil {
		panic("failed to create test message: " + err.Error())
	}
	return msg
}

// CreateMessageWithCorrelation createth a message with a correlation ID.
func CreateMessageWithCorrelation(from, to, content, correlationID string) *message.Message {
	msg := CreateSimpleMessage(from, to, content)
	msg.CorrelationID = correlationID
	return msg
}

// CreateReplyMessage createth a reply message to another message.
func CreateReplyMessage(from, to, content string, replyTo *message.Message) *message.Message {
	msg := CreateSimpleMessage(from, to, content)
	msg.ReplyTo = replyTo.ID
	msg.CorrelationID = replyTo.CorrelationID
	return msg
}

// MockActor representeth a mock actor for testing.
type MockActor struct {
	*actor.Actor
	ReceivedMessages []*message.Message
	SentMessages     []*message.Message
}

// NewMockActor createth a new mock actor.
func NewMockActor(id string) *MockActor {
	return &MockActor{
		Actor:            CreateTestActor(id),
		ReceivedMessages: make([]*message.Message, 0),
		SentMessages:     make([]*message.Message, 0),
	}
}

// ReceiveMessage recordeth a received message.
func (m *MockActor) ReceiveMessage(msg *message.Message) {
	m.ReceivedMessages = append(m.ReceivedMessages, msg)
}

// SendMessage recordeth a sent message.
func (m *MockActor) SendMessage(msg *message.Message) {
	m.SentMessages = append(m.SentMessages, msg)
}

// GetLastReceived returneth the last received message.
func (m *MockActor) GetLastReceived() *message.Message {
	if len(m.ReceivedMessages) == 0 {
		return nil
	}
	return m.ReceivedMessages[len(m.ReceivedMessages)-1]
}

// GetLastSent returneth the last sent message.
func (m *MockActor) GetLastSent() *message.Message {
	if len(m.SentMessages) == 0 {
		return nil
	}
	return m.SentMessages[len(m.SentMessages)-1]
}

// ClearMessages cleareth all recorded messages.
func (m *MockActor) ClearMessages() {
	m.ReceivedMessages = make([]*message.Message, 0)
	m.SentMessages = make([]*message.Message, 0)
}

// MessageBuilder provideth a fluent interface for building test messages.
type MessageBuilder struct {
	from          string
	to            string
	content       string
	correlationID string
	replyTo       string
	headers       map[string]string
}

// NewMessageBuilder createth a new message builder.
func NewMessageBuilder() *MessageBuilder {
	return &MessageBuilder{
		headers: make(map[string]string),
	}
}

// From seteth the sender ID.
func (mb *MessageBuilder) From(from string) *MessageBuilder {
	mb.from = from
	return mb
}

// To seteth the recipient ID.
func (mb *MessageBuilder) To(to string) *MessageBuilder {
	mb.to = to
	return mb
}

// WithContent seteth the message content.
func (mb *MessageBuilder) WithContent(content string) *MessageBuilder {
	mb.content = content
	return mb
}

// WithCorrelation seteth the correlation ID.
func (mb *MessageBuilder) WithCorrelation(id string) *MessageBuilder {
	mb.correlationID = id
	return mb
}

// WithReplyTo seteth the reply-to message ID.
func (mb *MessageBuilder) WithReplyTo(id string) *MessageBuilder {
	mb.replyTo = id
	return mb
}

// WithHeader addeth a header to the message.
func (mb *MessageBuilder) WithHeader(key, value string) *MessageBuilder {
	mb.headers[key] = value
	return mb
}

// Build buildeth the message.
func (mb *MessageBuilder) Build() *message.Message {
	msg := CreateSimpleMessage(mb.from, mb.to, mb.content)
	msg.CorrelationID = mb.correlationID
	msg.ReplyTo = mb.replyTo

	for key, value := range mb.headers {
		msg.Headers[key] = value
	}

	return msg
}

// TestScenario representeth a reusable test scenario.
type TestScenario struct {
	Name        string
	Description string
	Setup       func(*TestSystem) error
	Execute     func(*TestSystem) error
	Verify      func(*TestSystem) error
	Teardown    func(*TestSystem) error
}

// Run runneth the test scenario.
func (ts *TestScenario) Run(testSys *TestSystem) error {
	if ts.Setup != nil {
		if err := ts.Setup(testSys); err != nil {
			return err
		}
	}

	if ts.Execute != nil {
		if err := ts.Execute(testSys); err != nil {
			return err
		}
	}

	if ts.Verify != nil {
		if err := ts.Verify(testSys); err != nil {
			return err
		}
	}

	if ts.Teardown != nil {
		if err := ts.Teardown(testSys); err != nil {
			return err
		}
	}

	return nil
}

// CommonTestMessages provideth common test message templates.
var CommonTestMessages = struct {
	Greeting string
	Farewell string
	Question string
	Answer   string
	Error    string
}{
	Greeting: "Hail, good fellow!",
	Farewell: "Fare thee well!",
	Question: "How dost thou fare?",
	Answer:   "I fare well, I thank thee.",
	Error:    "An error hath occurred!",
}

// CreateActorPair createth two actors for testing communication.
func CreateActorPair(sys *actor.ActorSystem, id1, id2 string) (*actor.Actor, *actor.Actor, error) {
	a1, err := sys.CreateActor(id1, DefaultVersion)
	if err != nil {
		return nil, nil, err
	}

	a2, err := sys.CreateActor(id2, DefaultVersion)
	if err != nil {
		return nil, nil, err
	}

	return a1, a2, nil
}

// CreateActorGroup createth multiple actors for testing.
func CreateActorGroup(sys *actor.ActorSystem, ids []string) ([]*actor.Actor, error) {
	actors := make([]*actor.Actor, 0, len(ids))

	for _, id := range ids {
		a, err := sys.CreateActor(id, DefaultVersion)
		if err != nil {
			return nil, err
		}
		actors = append(actors, a)
	}

	return actors, nil
}

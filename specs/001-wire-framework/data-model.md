# Data Model: Wire Framework

**Feature**: Wire Framework (001-wire-framework)
**Date**: 2025-11-19

## Overview

This document defineth the core entities and their relationships within the Wire Framework. Each entity correspondeth to a Go type with clear responsibilities and state management.

## Core Entities

### 1. Actor

An independent computational entity that receiveth and sendeth messages through mailbox channels.

**Properties**:
- `ID` (string): Unique identifier for the actor (UUID or human-readable name)
- `State` (ActorState enum): Current lifecycle state
- `Mailbox` (chan Message): Buffered channel receiving messages
- `SupportedProtocols` ([]Version): List of protocol versions this actor supporteth
- `Behaviors` ([]Behavior): Ordered list of composed behaviors
- `Version` (Version): Actor implementation version
- `Metadata` (map[string]string): Additional actor metadata
- `Supervisor` (*Actor): Reference to supervising actor (optional)
- `CreatedAt` (time.Time): Actor creation timestamp
- `Context` (context.Context): Cancellation context for shutdown

**States** (ActorState enum):
- `Created`: Actor initialized but not yet processing messages
- `Active`: Actor running and processing messages
- `Paused`: Actor temporarily stopped processing
- `Shutdown`: Actor terminated, mailbox closed

**State Transitions**:
```text
Created → Active    : Start() called, begin processing mailbox
Active → Paused     : Pause() called, stop processing but keep mailbox
Paused → Active     : Resume() called, continue processing
Active → Shutdown   : Stop() called or context cancelled
Paused → Shutdown   : Stop() called or context cancelled
```

**Relationships**:
- Actor SENDS multiple Messages (1:N)
- Actor RECEIVES multiple Messages (1:N)
- Actor HAS multiple Behaviors (1:N, ordered composition)
- Actor SUPPORTS multiple Protocols (N:M)
- Actor MAY HAVE one Supervisor (N:1)
- Actor HAS multiple Observers attached (1:N)

**Validation Rules**:
- ID must be non-empty and unique within actor system
- Mailbox must have positive buffer size
- SupportedProtocols must contain at least one version
- Behaviors list order defineth execution order
- Version must follow semantic versioning (MAJOR.MINOR.BUILD)

**Example (Go)**:
```go
type ActorState int

const (
    Created ActorState = iota
    Active
    Paused
    Shutdown
)

type Actor struct {
    ID                 string
    State              ActorState
    Mailbox            chan Message
    SupportedProtocols []Version
    Behaviors          []Behavior
    Version            Version
    Metadata           map[string]string
    Supervisor         *Actor
    CreatedAt          time.Time
    Context            context.Context
    cancel             context.CancelFunc
    observers          []Observer
}
```

---

### 2. Message

A text-based communication unit exchanged betwixt actors.

**Properties**:
- `ID` (string): Unique message identifier (UUID)
- `SenderID` (string): Identifier of sending actor
- `RecipientID` (string): Identifier of receiving actor
- `Content` (string): Text payload of the message
- `ProtocolVersion` (Version): Protocol version used for this message
- `CorrelationID` (string): ID for tracing related messages
- `Timestamp` (time.Time): When message was created
- `Headers` (map[string]string): Additional metadata headers
- `ReplyTo` (string): Optional actor ID for reply routing

**Validation Rules**:
- ID must be unique (UUID v4 recommended)
- SenderID and RecipientID must be non-empty
- Content must be valid UTF-8 text
- Content size should be <1MB (performance assumption)
- ProtocolVersion must be valid semantic version
- CorrelationID should be preserved across message chains
- Timestamp must be set at creation time

**Relationships**:
- Message SENT BY one Actor (N:1)
- Message RECEIVED BY one Actor (N:1)
- Message USES one Protocol version (N:1)
- Message PROCESSED BY multiple Behaviors in sequence (N:M)
- Message OBSERVED BY multiple Observers (N:M)

**Example (Go)**:
```go
type Message struct {
    ID              string
    SenderID        string
    RecipientID     string
    Content         string
    ProtocolVersion Version
    CorrelationID   string
    Timestamp       time.Time
    Headers         map[string]string
    ReplyTo         string
}
```

---

### 3. Protocol

A versioned specification for message format and communication semantics.

**Properties**:
- `Version` (Version): Semantic version number (MAJOR.MINOR.BUILD)
- `Name` (string): Protocol name (e.g., "wire-protocol")
- `FormatRules` (map[string]interface{}): Message format constraints
- `Capabilities` ([]string): Feature flags this version supporteth
- `CompatibleWith` ([]Version): Versions compatible with this one

**Validation Rules**:
- Version must follow semantic versioning strictly
- Name must be non-empty and consistent across versions
- MAJOR version mismatch = incompatible
- MINOR/BUILD versions backward compatible
- FormatRules must be parseable JSON schema

**Relationships**:
- Protocol SUPPORTED BY multiple Actors (1:N)
- Protocol USED BY multiple Messages (1:N)
- Protocol NEGOTIATED IN ProtocolNegotiation (N:1)

**Compatibility Rules**:
- MAJOR version must match exactly
- MINOR version: higher supporteth lower (e.g., 1.5.x can communicate with 1.3.x)
- BUILD version: always compatible within same MAJOR.MINOR

**Example (Go)**:
```go
type Protocol struct {
    Version       Version
    Name          string
    FormatRules   map[string]interface{} // JSON schema
    Capabilities  []string
    CompatibleWith []Version
}
```

---

### 4. Version

Semantic version representation for protocols and actors.

**Properties**:
- `Major` (int): Major version (breaking changes)
- `Minor` (int): Minor version (backward-compatible features)
- `Build` (int): Build number (backward-compatible fixes)

**Validation Rules**:
- Major, Minor, Build must all be >= 0
- String format: "MAJOR.MINOR.BUILD" (e.g., "1.2.3")
- Comparison: Major first, then Minor, then Build

**Example (Go)**:
```go
type Version struct {
    Major int
    Minor int
    Build int
}

func (v Version) String() string {
    return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Build)
}

func (v Version) CompatibleWith(other Version) bool {
    return v.Major == other.Major
}
```

---

### 5. Behavior

A reusable message processing component that can be composed into actors.

**Properties**:
- `Name` (string): Behavior identifier (e.g., "logging", "validation")
- `Process` (func(Message, Next) (Message, error)): Processing function
- `Config` (map[string]interface{}): Behavior configuration
- `Order` (int): Position in behavior chain (set at composition time)

**Validation Rules**:
- Name must be unique within actor's behavior list
- Process function must not be nil
- Must either pass message to Next or return error
- Should not block indefinitely
- Should be stateless or use actor-local state only

**Relationships**:
- Behavior COMPOSED INTO multiple Actors (N:M)
- Behaviors CHAINED in sequence within actor (1:N)

**Built-in Behaviors**:
- `LoggingBehavior`: Logs all messages passing through
- `ValidationBehavior`: Validates message format against rules
- `TransformBehavior`: Transforms message content
- `FilterBehavior`: Filters messages based on criteria
- `RateLimitBehavior`: Applies rate limiting

**Example (Go)**:
```go
type NextFunc func(Message) (Message, error)

type Behavior interface {
    Name() string
    Process(msg Message, next NextFunc) (Message, error)
    Config() map[string]interface{}
}

// Built-in logging behavior
type LoggingBehavior struct {
    logger Logger
}

func (b *LoggingBehavior) Process(msg Message, next NextFunc) (Message, error) {
    b.logger.Info("Processing message", "id", msg.ID, "from", msg.SenderID)
    result, err := next(msg)
    if err != nil {
        b.logger.Error("Message processing failed", "error", err)
    }
    return result, err
}
```

---

### 6. Observer

A monitoring component that receiveth notifications about message lifecycle events.

**Properties**:
- `ID` (string): Unique observer identifier
- `OnMessageSent` (func(MessageEvent)): Callback when message sent
- `OnMessageReceived` (func(MessageEvent)): Callback when message received
- `OnMessageProcessed` (func(MessageEvent)): Callback when message processed
- `OnError` (func(ErrorEvent)): Callback when error occureth
- `Filter` (func(MessageEvent) bool): Optional event filter

**Validation Rules**:
- At least one callback must be non-nil
- Callbacks must not block (run asynchronously)
- Filter function must return quickly
- Observers must not modify message content

**Relationships**:
- Observer ATTACHED TO multiple Actors (N:M)
- Observer RECEIVES events from multiple Messages (N:M)

**Event Types**:
```go
type MessageEvent struct {
    Timestamp   time.Time
    ActorID     string
    Message     Message
    EventType   EventType
}

type EventType int

const (
    MessageSent EventType = iota
    MessageReceived
    MessageProcessed
    MessageRejected
)

type ErrorEvent struct {
    Timestamp   time.Time
    ActorID     string
    Message     Message
    Error       error
}
```

**Example (Go)**:
```go
type Observer interface {
    ID() string
    OnMessageSent(event MessageEvent)
    OnMessageReceived(event MessageEvent)
    OnMessageProcessed(event MessageEvent)
    OnError(event ErrorEvent)
    Filter(event MessageEvent) bool
}

// Structured logging observer
type LoggerObserver struct {
    id     string
    logger StructuredLogger
}

func (o *LoggerObserver) OnMessageSent(event MessageEvent) {
    o.logger.Log(map[string]interface{}{
        "event":          "message_sent",
        "timestamp":      event.Timestamp,
        "actor_id":       event.ActorID,
        "message_id":     event.Message.ID,
        "correlation_id": event.Message.CorrelationID,
        "sender":         event.Message.SenderID,
        "recipient":      event.Message.RecipientID,
    })
}
```

---

### 7. ActorSystem

A container managing multiple actors and their interactions.

**Properties**:
- `Actors` (map[string]*Actor): Registry of actors by ID
- `MessageRouter` (*Router): Routes messages betwixt actors
- `Config` (SystemConfig): System-wide configuration
- `Context` (context.Context): Cancellation context for entire system
- `Observers` ([]Observer): System-wide observers
- `StartedAt` (time.Time): System start timestamp

**Validation Rules**:
- Actor IDs must be unique within system
- MessageRouter must be initialized before starting system
- System context must propagate to all actors

**Relationships**:
- ActorSystem CONTAINS multiple Actors (1:N)
- ActorSystem HAS one MessageRouter (1:1)
- ActorSystem HAS multiple Observers (1:N)

**Example (Go)**:
```go
type ActorSystem struct {
    actors        map[string]*Actor
    router        *Router
    config        SystemConfig
    context       context.Context
    cancel        context.CancelFunc
    observers     []Observer
    startedAt     time.Time
    mu            sync.RWMutex
}

type SystemConfig struct {
    MaxActors         int
    DefaultMailboxSize int
    PersistenceEnabled bool
    PersistencePath    string
}
```

---

### 8. Router

Routes messages from sender actors to recipient actors.

**Properties**:
- `System` (*ActorSystem): Reference to parent system
- `RoutingTable` (map[string]string): Actor ID → location mapping
- `DeliveryStrategy` (DeliveryStrategy): How messages are delivered

**Delivery Strategies**:
- `DirectDelivery`: Send directly to actor's mailbox channel
- `BufferedDelivery`: Use intermediate buffer for backpressure
- `NetworkDelivery`: Send over network (future extension)

**Validation Rules**:
- RecipientID must exist in system's actor registry
- Mailbox channel must not be closed
- Handle mailbox full scenario (backpressure)

**Example (Go)**:
```go
type Router struct {
    system          *ActorSystem
    routingTable    map[string]string
    deliveryStrategy DeliveryStrategy
}

func (r *Router) Route(msg Message) error {
    recipient, exists := r.system.actors[msg.RecipientID]
    if !exists {
        return fmt.Errorf("recipient actor not found: %s", msg.RecipientID)
    }

    select {
    case recipient.Mailbox <- msg:
        return nil
    case <-time.After(5 * time.Second):
        return fmt.Errorf("mailbox full, message delivery timeout")
    }
}
```

---

## Entity Relationship Diagram

```text
┌──────────────┐           ┌──────────────┐
│ ActorSystem  │ 1     N   │    Actor     │
│              ├───────────┤              │
│ - actors     │  contains │ - ID         │
│ - router     │           │ - State      │
│ - observers  │           │ - Mailbox    │
└──────┬───────┘           └──────┬───────┘
       │ 1                        │ N
       │                          │
       │ 1                        │ sends/receives
       ├──────────────┐           │
       │              │           │ N
┌──────▼───────┐      │      ┌────▼─────────┐
│    Router    │      │      │   Message    │
│              │      │      │              │
│ - routes     │      │      │ - Content    │
└──────────────┘      │      │ - Protocol   │
                      │      └──────┬───────┘
                      │             │ uses
                      │             │ N
                      │      ┌──────▼───────┐
                      │      │   Protocol   │
                      │      │              │
                      │      │ - Version    │
                      │      └──────────────┘
                      │
                      │ N
                 ┌────▼─────────┐
                 │   Observer   │
                 │              │
                 │ - callbacks  │
                 └──────┬───────┘
                        │ observes
                        │ N
                 ┌──────▼───────┐
                 │   Behavior   │
                 │              │
                 │ - Process    │
                 └──────────────┘
                        │
                        │ composed into
                        │ N:M
                   (back to Actor)
```

## Data Flow

### Message Sending Flow

```text
1. Sender Actor createth Message
2. Message assigned ID, timestamp, correlation ID
3. Sender calleth Router.Route(message)
4. Router looketh up recipient in actor registry
5. Router checketh protocol compatibility
6. If incompatible: Protocol negotiation occureth
7. Router sendeth message to recipient's Mailbox channel
8. Observers notified asynchronously (MessageSent event)
```

### Message Processing Flow

```text
1. Actor receiveth Message from Mailbox channel
2. Observers notified (MessageReceived event)
3. Message passeth through Behavior chain (B1 → B2 → B3)
4. Each Behavior can modify, reject, or pass message
5. Final handler processseth message
6. Observers notified (MessageProcessed event)
7. If error occureth: Observers notified (Error event)
```

### Protocol Negotiation Flow

```text
1. Actor A wanteth to send message to Actor B (first contact)
2. A advertiseth supported protocols: [v1.2.0, v1.1.0]
3. B advertiseth supported protocols: [v1.3.0, v1.2.0, v1.0.0]
4. Framework computeth intersection: [v1.2.0]
5. Framework selecteth highest version: v1.2.0
6. Negotiation complete, cached for future messages
7. All subsequent messages use v1.2.0
```

## Persistence Schema (Optional File-Based)

### Message Log Format (Append-Only)

```json
{
  "type": "message",
  "id": "msg-uuid",
  "sender_id": "actor-1",
  "recipient_id": "actor-2",
  "content": "Hello, World!",
  "protocol_version": "1.2.0",
  "correlation_id": "trace-uuid",
  "timestamp": "2025-11-19T12:34:56Z",
  "headers": {"priority": "high"}
}
```

### Actor State Snapshot Format

```json
{
  "type": "actor_snapshot",
  "id": "actor-1",
  "state": "Active",
  "version": "1.0.0",
  "supported_protocols": ["1.2.0", "1.1.0"],
  "metadata": {"role": "coordinator"},
  "timestamp": "2025-11-19T12:34:56Z"
}
```

## Indexes and Lookups

### Required Indexes
- **Actor by ID**: O(1) lookup via map[string]*Actor
- **Messages by CorrelationID**: O(1) lookup for tracing (in-memory cache)
- **Protocol compatibility cache**: O(1) lookup for negotiated protocols

### Optional Indexes (for querying)
- Messages by timestamp (sorted for history queries)
- Messages by sender/recipient (for actor-specific history)

## Concurrency Considerations

### Thread Safety
- **Actor**: Internal state protected by goroutine confinement (single goroutine per actor)
- **ActorSystem**: actors map protected by sync.RWMutex
- **Router**: Read-only after initialization (no mutex needed)
- **Message**: Immutable after creation
- **Observers**: Must be thread-safe (called from multiple goroutines)

### Channel Usage
- **Actor.Mailbox**: Buffered channel (e.g., 100 messages)
- **Backpressure**: Send with timeout to detect full mailbox
- **Shutdown**: Close mailbox channel to signal termination

## Validation Checklist

For each entity implementation:
- [ ] All required fields present
- [ ] Validation rules enforced at creation
- [ ] State transitions follow diagram
- [ ] Relationships properly maintained
- [ ] Concurrency safety verified
- [ ] Example code provided
- [ ] Test cases cover edge cases

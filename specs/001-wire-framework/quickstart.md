# Quickstart Guide: Wire Framework

**Feature**: Wire Framework (001-wire-framework)
**Date**: 2025-11-19

## Overview

This guide provideth hands-on scenarios to quickly learn the Wire Framework. Each scenario mapeth to user stories from the specification and demonstrateth core capabilities through practical examples.

## Prerequisites

```bash
# Install Wire Framework
go install github.com/user/wire/...@latest

# Verify installation
wire-actor --version
wire-message --version
wire-protocol --version
wire-observer --version

# Create workspace
mkdir wire-demo && cd wire-demo
```

## Scenario 1: Create Simple Actor System (User Story 1 - P1)

**Goal**: Create two actors, exchange messages, observe message flow.

**Steps**:

```bash
# Step 1: Create first actor
wire-actor create alice \
  --protocols "1.0.0" \
  --mailbox-size 100 \
  --version "1.0.0"

# Step 2: Start the actor
wire-actor start alice

# Step 3: Create second actor
wire-actor create bob \
  --protocols "1.0.0" \
  --mailbox-size 100 \
  --version "1.0.0"

# Step 4: Start the second actor
wire-actor start bob

# Step 5: Check both actors are running
wire-actor list --state active

# Step 6: Send message from Alice to Bob
echo "Hello, Bob!" | wire-message send \
  --from alice \
  --to bob

# Step 7: Receive message at Bob
wire-message receive --actor bob --no-block

# Step 8: Send reply from Bob to Alice
echo "Hello, Alice!" | wire-message send \
  --from bob \
  --to alice

# Step 9: Check message history for Alice
wire-actor history alice --limit 10

# Step 10: View message flows
wire-message flows --since "$(date -u -v-1H '+%Y-%m-%dT%H:%M:%SZ')"
```

**Expected Output**:
```text
Actor created successfully
ID: alice
State: created
...

Actor started successfully
ID: alice
State: active

Actors (2 total)
ID      State    Version  Mailbox  Uptime
alice   active   1.0.0    0/100    0s
bob     active   1.0.0    0/100    0s

Message sent successfully
ID: msg-uuid-1
From: alice
To: bob
...

Message received
ID: msg-uuid-1
From: alice
Content: Hello, Bob!
...

Message Flows (last 1 hour)
alice → bob   (1 message)
bob → alice   (1 message)
```

**Acceptance Criteria Verified**:
- ✅ Actors created with unique identifiers
- ✅ Messages sent and received betwixt actors
- ✅ Message history shows chronological order
- ✅ Message flows observable

---

## Scenario 2: CLI-Based Actor Control (User Story 2 - P1)

**Goal**: Use CLI commands with both JSON and human-readable formats.

**Steps**:

```bash
# Step 1: Create actor with JSON output
wire-actor create carol \
  --protocols "1.0.0" \
  --format json

# Step 2: Start actor and capture JSON response
RESPONSE=$(wire-actor start carol --format json)
echo "$RESPONSE" | jq .

# Step 3: Send message via stdin with JSON config
cat <<EOF | wire-message send --format json
{
  "from": "carol",
  "to": "alice",
  "content": "Testing JSON format",
  "headers": {"priority": "high"}
}
EOF

# Step 4: Query actor status in human-readable format
wire-actor status carol --format human

# Step 5: Query same status in JSON format
wire-actor status carol --format json | jq .

# Step 6: Test error handling (try non-existent actor)
wire-actor status non-existent --format json || echo "Exit code: $?"
```

**Expected Output**:
```json
{
  "status": "created",
  "actor": {
    "id": "carol",
    "state": "created",
    "protocols": ["1.0.0"],
    "version": "1.0.0",
    "created_at": "2025-11-19T13:30:00Z"
  }
}
```

```text
Actor Status
ID: carol
State: active
Version: 1.0.0
...

Error: actor not found: non-existent
Exit code: 1
```

**Acceptance Criteria Verified**:
- ✅ CLI commands return JSON format when requested
- ✅ CLI commands return human-readable format
- ✅ Stdin input supported for message content
- ✅ Errors appeareth on stderr with non-zero exit codes

---

## Scenario 3: Dynamic Protocol Negotiation (User Story 3 - P2)

**Goal**: Actors with different protocol versions negotiate compatible version.

**Steps**:

```bash
# Step 1: Register multiple protocol versions
wire-protocol register --name wire-protocol --version 1.0.0
wire-protocol register --name wire-protocol --version 1.1.0
wire-protocol register --name wire-protocol --version 1.2.0

# Step 2: Create actor supporting v1.2.0 and v1.1.0
wire-actor create dave \
  --protocols "1.2.0,1.1.0" \
  --version "1.0.0"

# Step 3: Create actor supporting v1.3.0, v1.2.0, and v1.0.0
wire-actor create eve \
  --protocols "1.3.0,1.2.0,1.0.0" \
  --version "1.0.0"

# Step 4: Start both actors
wire-actor start dave
wire-actor start eve

# Step 5: Simulate protocol negotiation
wire-protocol negotiate --actor-a dave --actor-b eve

# Step 6: Send message (negotiation happens automatically)
echo "Protocol test" | wire-message send --from dave --to eve

# Step 7: Check negotiation cache
wire-protocol cache show

# Step 8: Test incompatible versions
wire-actor create frank --protocols "2.0.0"
wire-actor start frank

# This should fail with incompatibility error
wire-protocol negotiate --actor-a dave --actor-b frank || \
  echo "Expected: Protocol negotiation failed"

# Step 9: Check version compatibility manually
wire-protocol compat 1.2.0 1.3.0
wire-protocol compat 1.0.0 2.0.0
```

**Expected Output**:
```text
Protocol Negotiation

Actor A (dave)
  Supported: 1.2.0, 1.1.0

Actor B (eve)
  Supported: 1.3.0, 1.2.0, 1.0.0

Negotiated Version: 1.2.0
Negotiation Time: 5ms

...

Error: no compatible protocol versions (MAJOR mismatch)
Expected: Protocol negotiation failed

Compatibility Check
Version 1: 1.2.0
Version 2: 1.3.0
Compatible: YES

Compatibility Check
Version 1: 1.0.0
Version 2: 2.0.0
Compatible: NO
Reason: MAJOR version mismatch (1 != 2)
```

**Acceptance Criteria Verified**:
- ✅ Framework selecteth highest mutually-supported protocol
- ✅ Incompatible protocols detected and reported
- ✅ Protocol negotiation occureth before application messages
- ✅ Messages conformeth to negotiated protocol

---

## Scenario 4: Behavior Composition (User Story 4 - P2)

**Goal**: Compose multiple behaviors into actor for message processing.

**Steps**:

```bash
# Step 1: Create actor with logging and validation behaviors
wire-actor create grace \
  --protocols "1.0.0" \
  --behaviors "logging,validation" \
  --metadata "role=coordinator"

wire-actor start grace

# Step 2: Send valid message
echo "Valid message content" | wire-message send \
  --from alice \
  --to grace

# Step 3: Attach observer to see behavior execution
wire-observer attach \
  --actors grace \
  --type logger \
  --events processed \
  --structured

# Step 4: Send another message and watch processing
wire-observer watch --actors grace --follow &
WATCH_PID=$!

echo "Another message" | wire-message send \
  --from alice \
  --to grace

sleep 2
kill $WATCH_PID

# Step 5: Check structured logs
wire-observer logs --actor grace --limit 10 --format json
```

**Expected Output**:
```json
{
  "timestamp": "2025-11-19T13:35:00Z",
  "event": "message_processed",
  "actor_id": "grace",
  "message_id": "msg-uuid",
  "correlation_id": "trace-uuid",
  "behaviors_executed": ["logging", "validation"],
  "latency_ms": 2
}
```

**Acceptance Criteria Verified**:
- ✅ Behaviors composed into actor in declared order
- ✅ Each behavior receiveth messages sequentially
- ✅ Behaviors can modify or pass messages
- ✅ Behavior execution observable through logs

---

## Scenario 5: Observable Message Flows (User Story 5 - P2)

**Goal**: Attach observers to monitor message flows without affecting delivery.

**Steps**:

```bash
# Step 1: Create test actors
wire-actor create sender --protocols "1.0.0"
wire-actor create receiver --protocols "1.0.0"
wire-actor start sender
wire-actor start receiver

# Step 2: Attach observer before sending messages
OBSERVER_ID=$(wire-observer attach \
  --actors sender,receiver \
  --type logger \
  --events sent,received,processed \
  --output observer.log \
  --format json | jq -r '.observer.id')

echo "Observer attached: $OBSERVER_ID"

# Step 3: Send multiple messages
for i in {1..10}; do
  echo "Message $i" | wire-message send \
    --from sender \
    --to receiver \
    --correlation-id "batch-trace"
done

# Step 4: Wait for processing
sleep 2

# Step 5: View observer statistics
wire-observer stats --since "$(date -u -v-1H '+%Y-%m-%dT%H:%M:%SZ')"

# Step 6: Query logs by correlation ID
wire-observer logs --correlation-id batch-trace --format json

# Step 7: Trace message flow
wire-message trace batch-trace

# Step 8: Detach observer
wire-observer detach "$OBSERVER_ID"

# Step 9: Verify observer captured all events
cat observer.log | jq 'select(.event=="message_sent") | .message_id' | wc -l
cat observer.log | jq 'select(.event=="message_received") | .message_id' | wc -l
```

**Expected Output**:
```text
Observer attached: obs-uuid-123

Message sent successfully (x10)
...

Message Statistics (last 1 hour)
  Total messages: 10
  Sent: 10
  Received: 10
  Processed: 10
  Errors: 0

Latency
  Average: 5ms
  P95: 12ms
  P99: 18ms

Message Trace for batch-trace (10 messages)
...

Observer detached successfully
Events captured: 30 (10 sent + 10 received + 10 processed)

10
10
```

**Acceptance Criteria Verified**:
- ✅ Observer receiveth all message events with metadata
- ✅ Multiple observers can monitor same actors
- ✅ Structured logs in JSON format with correlation IDs
- ✅ Message delivery not delayed by observer processing

---

## Scenario 6: Test-First Development Support (User Story 6 - P1)

**Goal**: Write tests using framework test utilities before implementation.

**Test File** (`actor_test.go`):

```go
package wire_test

import (
    "testing"
    "github.com/user/wire/testutil"
    "github.com/user/wire/actor"
    "github.com/user/wire/message"
)

func TestActorMessageExchange(t *testing.T) {
    // Setup: Create test actor system (isolated)
    sys := testutil.NewTestSystem(t)
    defer sys.Cleanup()

    // Create mock actors
    alice := sys.CreateActor("alice")
    bob := sys.CreateActor("bob")

    // Send message from Alice to Bob
    msg := message.New("alice", "bob", "Hello, Bob!")
    sys.Send(alice, bob, msg)

    // Assert Bob received message
    testutil.AssertMessageReceived(t, bob, msg.ID, 1*time.Second)

    // Assert message content matches
    received := sys.LastMessageFor(bob)
    testutil.AssertEqual(t, msg.Content, received.Content)

    // Assert message order preserved
    msg2 := message.New("alice", "bob", "Second message")
    sys.Send(alice, bob, msg2)

    messages := sys.AllMessagesFor(bob)
    testutil.AssertEqual(t, 2, len(messages))
    testutil.AssertEqual(t, msg.ID, messages[0].ID)
    testutil.AssertEqual(t, msg2.ID, messages[1].ID)
}

func TestActorIsolation(t *testing.T) {
    // Create two test systems (must be isolated)
    sys1 := testutil.NewTestSystem(t)
    sys2 := testutil.NewTestSystem(t)
    defer sys1.Cleanup()
    defer sys2.Cleanup()

    // Create actors with same ID in different systems
    alice1 := sys1.CreateActor("alice")
    alice2 := sys2.CreateActor("alice")

    // Send message in system 1
    msg := message.New("alice", "alice", "Self message")
    sys1.Send(alice1, alice1, msg)

    // Assert system 2 not affected
    testutil.AssertNoMessages(t, alice2)
}
```

**Running Tests**:

```bash
# Run all tests
go test ./... -v

# Run specific test
go test -run TestActorMessageExchange -v

# Run tests with coverage
go test ./... -cover

# Generate coverage report
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

**Expected Output**:
```text
=== RUN   TestActorMessageExchange
--- PASS: TestActorMessageExchange (0.01s)
=== RUN   TestActorIsolation
--- PASS: TestActorIsolation (0.00s)
PASS
coverage: 85.2% of statements
ok      github.com/user/wire    0.123s
```

**Acceptance Criteria Verified**:
- ✅ Test utilities create mock actors
- ✅ Assertions verify message receipt and content
- ✅ Test environments isolated (no cross-contamination)
- ✅ Clear failure messages when tests fail

---

## Scenario 7: Versioned Component Evolution (User Story 7 - P3)

**Goal**: Deploy actors with different versions and verify compatibility.

**Steps**:

```bash
# Step 1: Create actors with different versions
wire-actor create app-v1 \
  --protocols "1.0.0" \
  --version "1.0.0" \
  --metadata "app-version=1.0.0"

wire-actor create app-v2 \
  --protocols "1.1.0,1.0.0" \
  --version "1.1.0" \
  --metadata "app-version=1.1.0"

wire-actor create app-v3 \
  --protocols "1.2.0,1.1.0,1.0.0" \
  --version "1.2.0" \
  --metadata "app-version=1.2.0"

# Step 2: Start all actors
wire-actor start app-v1
wire-actor start app-v2
wire-actor start app-v3

# Step 3: Verify v1 and v2 can communicate (compatible)
wire-protocol negotiate --actor-a app-v1 --actor-b app-v2
echo "Compatible versions communicate" | \
  wire-message send --from app-v1 --to app-v2

# Step 4: Verify v2 and v3 can communicate
wire-protocol negotiate --actor-a app-v2 --actor-b app-v3
echo "Compatible versions communicate" | \
  wire-message send --from app-v2 --to app-v3

# Step 5: Create incompatible v2.0.0 actor (breaking change)
wire-actor create app-v2-breaking \
  --protocols "2.0.0" \
  --version "2.0.0" \
  --metadata "app-version=2.0.0"

wire-actor start app-v2-breaking

# Step 6: Verify v1 and v2-breaking cannot communicate
wire-protocol negotiate --actor-a app-v1 --actor-b app-v2-breaking || \
  echo "Expected: Incompatible MAJOR versions"

# Step 7: List all actors with versions
wire-actor list --format json | \
  jq '.actors[] | {id: .id, version: .version, state: .state}'

# Step 8: Query version metadata
wire-actor status app-v3 --format json | \
  jq '.actor.version, .actor.metadata'
```

**Expected Output**:
```text
Negotiated Version: 1.0.0
Message sent successfully

Negotiated Version: 1.1.0
Message sent successfully

Error: no compatible protocol versions (MAJOR mismatch)
Expected: Incompatible MAJOR versions

{
  "id": "app-v1",
  "version": "1.0.0",
  "state": "active"
}
{
  "id": "app-v2",
  "version": "1.1.0",
  "state": "active"
}
{
  "id": "app-v3",
  "version": "1.2.0",
  "state": "active"
}
{
  "id": "app-v2-breaking",
  "version": "2.0.0",
  "state": "active"
}

"1.2.0"
{
  "app-version": "1.2.0"
}
```

**Acceptance Criteria Verified**:
- ✅ Actors with compatible versions communicate
- ✅ Framework detecteth MAJOR version incompatibility
- ✅ Version information appeareth in diagnostic output
- ✅ Concurrent versions run without conflicts

---

## Common Patterns

### Pattern 1: Request-Reply

```bash
# Actor A sends request
echo '{"action": "get_user", "user_id": 123}' | \
  wire-message send \
    --from service-a \
    --to service-b \
    --reply-to service-a \
    --correlation-id req-123

# Actor B receives and processes
RESPONSE=$(wire-message receive --actor service-b --format json)
USER_ID=$(echo "$RESPONSE" | jq -r '.message.content' | jq -r '.user_id')

# Actor B sends reply
echo "{\"user_id\": $USER_ID, \"name\": \"John\"}" | \
  wire-message send \
    --from service-b \
    --to service-a \
    --correlation-id req-123
```

### Pattern 2: Fan-Out / Fan-In

```bash
# Create coordinator and workers
wire-actor create coordinator --protocols "1.0.0"
wire-actor create worker-1 --protocols "1.0.0"
wire-actor create worker-2 --protocols "1.0.0"
wire-actor create worker-3 --protocols "1.0.0"

wire-actor start coordinator
wire-actor start worker-1
wire-actor start worker-2
wire-actor start worker-3

# Coordinator fans out to workers
CORRELATION_ID="fanout-$(date +%s)"
for worker in worker-1 worker-2 worker-3; do
  echo "Task for $worker" | \
    wire-message send \
      --from coordinator \
      --to $worker \
      --correlation-id "$CORRELATION_ID"
done

# Trace all messages in fan-out
wire-message trace "$CORRELATION_ID"
```

### Pattern 3: Pipeline Processing

```bash
# Create pipeline stages
wire-actor create stage-1 --protocols "1.0.0" --behaviors "logging,validation"
wire-actor create stage-2 --protocols "1.0.0" --behaviors "logging,transform"
wire-actor create stage-3 --protocols "1.0.0" --behaviors "logging"

for stage in stage-1 stage-2 stage-3; do
  wire-actor start $stage
done

# Send message through pipeline
echo "Raw data" | \
  wire-message send --from input --to stage-1

# stage-1 processes and forwards to stage-2
# stage-2 processes and forwards to stage-3
# stage-3 produces final output

# Observe entire pipeline
wire-observer watch --actors stage-1,stage-2,stage-3 --follow
```

## Troubleshooting

### Issue: Actor not found
```bash
# List all actors
wire-actor list

# Check if actor exists but stopped
wire-actor status <actor-id>
```

### Issue: Message delivery timeout
```bash
# Check recipient mailbox status
wire-actor status <recipient-id> | grep -i mailbox

# If mailbox full, recipient may be paused or slow
```

### Issue: Protocol negotiation failed
```bash
# Check supported protocols for both actors
wire-actor status <actor-a> --format json | jq '.actor.protocols'
wire-actor status <actor-b> --format json | jq '.actor.protocols'

# Manually check compatibility
wire-protocol compat <version-a> <version-b>
```

### Issue: No messages in history
```bash
# Check observer logs
wire-observer logs --actor <actor-id> --limit 100

# Enable message persistence if not already enabled
# (Check configuration in ~/.wire/actor-config.json)
```

## Next Steps

1. **Read API Documentation**: Explore detailed API docs for each package
2. **Study Examples**: Review examples/ directory for complete applications
3. **Write Tests**: Use testutil package to write comprehensive tests
4. **Build Application**: Create your first actor-based application
5. **Join Community**: Contribute and ask questions (GitHub issues)

## Resources

- **API Documentation**: [docs/api/](../docs/api/)
- **Architecture Guide**: [docs/architecture.md](../docs/architecture.md)
- **Best Practices**: [docs/best-practices.md](../docs/best-practices.md)
- **Contributing**: [CONTRIBUTING.md](../CONTRIBUTING.md)
- **Examples**: [examples/](../examples/)

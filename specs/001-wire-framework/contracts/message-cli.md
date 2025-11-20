# Message CLI Contract

**Package**: `message/cmd`
**Binary**: `wire-message`

## Overview

CLI interface for message passing operations betwixt actors. Supporteth sending messages, querying message status, and inspecting message flows.

## Global Flags

```text
--format <json|human>    Output format (default: human)
--help, -h               Show help message
--version, -v            Show version information
```

## Commands

### send

Sendeth a text message from one actor to another.

**Usage**:
```bash
wire-message send --from <sender-id> --to <recipient-id> [flags]
```

**Flags**:
```text
--from <actor-id>        Sender actor ID (required)
--to <actor-id>          Recipient actor ID (required)
--content <text>         Message content (if not provided via stdin)
--correlation-id <id>    Correlation ID for tracing (auto-generated if not provided)
--reply-to <actor-id>    Actor ID for replies
--header <key=value>     Additional headers (repeatable)
--protocol <version>     Force specific protocol version (default: negotiated)
```

**Input** (stdin, if --content not provided):
```text
Hello, this is a message!
Multi-line content is supported.
```

**Input** (stdin, JSON format):
```json
{
  "from": "actor-1",
  "to": "actor-2",
  "content": "Hello, World!",
  "correlation_id": "trace-123",
  "reply_to": "actor-1",
  "headers": {"priority": "high", "type": "request"}
}
```

**Output** (stdout, --format=json):
```json
{
  "status": "sent",
  "message": {
    "id": "msg-uuid",
    "sender_id": "actor-1",
    "recipient_id": "actor-2",
    "content": "Hello, World!",
    "protocol_version": "1.2.0",
    "correlation_id": "trace-123",
    "timestamp": "2025-11-19T12:40:00Z",
    "headers": {"priority": "high"}
  }
}
```

**Output** (stdout, --format=human):
```text
Message sent successfully
ID: msg-uuid
From: actor-1
To: actor-2
Protocol: 1.2.0
Timestamp: 2025-11-19T12:40:00Z
Correlation: trace-123
```

**Errors** (stderr):
```text
Error: sender actor not found: actor-1
Error: recipient actor not found: actor-2
Error: recipient mailbox full, delivery timeout
Error: protocol negotiation failed: no compatible versions
Error: message content exceeds 1MB limit
```

**Exit Codes**:
- `0`: Success (message sent)
- `1`: Actor not found
- `2`: Mailbox full / delivery timeout
- `3`: Protocol negotiation failed
- `4`: Invalid message content

---

### receive

Receiveth next message from actor's mailbox (blocking).

**Usage**:
```bash
wire-message receive --actor <actor-id> [flags]
```

**Flags**:
```text
--actor <actor-id>       Actor ID to receive from (required)
--timeout <duration>     Timeout for blocking receive (default: 30s)
--no-block               Return immediately if no messages
```

**Output** (stdout, --format=json):
```json
{
  "message": {
    "id": "msg-uuid",
    "sender_id": "actor-2",
    "recipient_id": "actor-1",
    "content": "Hello back!",
    "protocol_version": "1.2.0",
    "correlation_id": "trace-123",
    "timestamp": "2025-11-19T12:40:10Z",
    "headers": {"priority": "normal"}
  }
}
```

**Output** (stdout, --format=human):
```text
Message received
ID: msg-uuid
From: actor-2
Content: Hello back!
Correlation: trace-123
Timestamp: 2025-11-19T12:40:10Z
```

**Output** (stdout, --no-block, no messages):
```json
{
  "message": null,
  "status": "no_messages"
}
```

**Errors** (stderr):
```text
Error: actor not found: actor-1
Error: receive timeout after 30s
Error: actor not running (state: shutdown)
```

**Exit Codes**:
- `0`: Success (message received or no messages with --no-block)
- `1`: Actor not found
- `2`: Timeout
- `3`: Actor not running

---

### query

Queryeth message by ID to retrieve its current status and metadata.

**Usage**:
```bash
wire-message query <message-id>
```

**Output** (stdout, --format=json):
```json
{
  "message": {
    "id": "msg-uuid",
    "sender_id": "actor-1",
    "recipient_id": "actor-2",
    "content": "Hello, World!",
    "protocol_version": "1.2.0",
    "correlation_id": "trace-123",
    "timestamp": "2025-11-19T12:40:00Z",
    "headers": {"priority": "high"},
    "status": "delivered",
    "delivered_at": "2025-11-19T12:40:01Z"
  }
}
```

**Output** (stdout, --format=human):
```text
Message Details
ID: msg-uuid
From: actor-1
To: actor-2
Status: delivered
Protocol: 1.2.0
Content: Hello, World!
Sent: 2025-11-19T12:40:00Z
Delivered: 2025-11-19T12:40:01Z
```

**Errors** (stderr):
```text
Error: message not found: msg-uuid
```

**Exit Codes**:
- `0`: Success
- `1`: Message not found

---

### trace

Traceth all messages in a correlation chain.

**Usage**:
```bash
wire-message trace <correlation-id>
```

**Output** (stdout, --format=json):
```json
{
  "correlation_id": "trace-123",
  "messages": [
    {
      "id": "msg-uuid-1",
      "sender_id": "actor-1",
      "recipient_id": "actor-2",
      "content": "Request",
      "timestamp": "2025-11-19T12:40:00Z",
      "sequence": 1
    },
    {
      "id": "msg-uuid-2",
      "sender_id": "actor-2",
      "recipient_id": "actor-1",
      "content": "Response",
      "timestamp": "2025-11-19T12:40:05Z",
      "sequence": 2
    }
  ],
  "total": 2
}
```

**Output** (stdout, --format=human):
```text
Message Trace for trace-123 (2 messages)

[1] msg-uuid-1 | 12:40:00
    actor-1 → actor-2
    Content: Request

[2] msg-uuid-2 | 12:40:05
    actor-2 → actor-1
    Content: Response
```

**Exit Codes**:
- `0`: Success (even if no messages found)

---

### flows

Showeth message flows betwixt actors (observability view).

**Usage**:
```bash
wire-message flows [flags]
```

**Flags**:
```text
--since <timestamp>      Show flows since timestamp (default: last 1 hour)
--actors <ids>           Filter by actor IDs (comma-separated)
--limit <int>            Limit number of messages (default: 100)
```

**Output** (stdout, --format=json):
```json
{
  "flows": [
    {
      "source": "actor-1",
      "destination": "actor-2",
      "message_count": 5,
      "last_message_at": "2025-11-19T12:45:00Z"
    },
    {
      "source": "actor-2",
      "destination": "actor-3",
      "message_count": 3,
      "last_message_at": "2025-11-19T12:44:00Z"
    }
  ],
  "total_flows": 2,
  "total_messages": 8
}
```

**Output** (stdout, --format=human):
```text
Message Flows (last 1 hour)

actor-1 → actor-2   (5 messages)
    Last: 2025-11-19T12:45:00Z

actor-2 → actor-3   (3 messages)
    Last: 2025-11-19T12:44:00Z

Total: 2 flows, 8 messages
```

**Exit Codes**:
- `0`: Success

---

## Environment Variables

```text
WIRE_MESSAGE_SYSTEM_URL      URL of actor system (default: localhost)
WIRE_MESSAGE_DEFAULT_FORMAT  Default output format (json|human)
WIRE_MESSAGE_TIMEOUT         Default timeout for operations (default: 30s)
```

## Examples

### Send message with content from command line
```bash
wire-message send --from actor-1 --to actor-2 --content "Hello, World!"
```

### Send message with content from stdin
```bash
echo "Hello from stdin" | wire-message send --from actor-1 --to actor-2
```

### Send JSON-formatted message
```bash
cat message.json | wire-message send --format json
```

### Receive message with timeout
```bash
wire-message receive --actor actor-1 --timeout 60s
```

### Query message status
```bash
wire-message query msg-uuid-123
```

### Trace correlated messages
```bash
wire-message trace trace-correlation-id
```

### View message flows
```bash
wire-message flows --since 2025-11-19T12:00:00Z --actors actor-1,actor-2
```

### Pipe message content to another command
```bash
wire-message receive --actor actor-1 --format json | jq -r '.message.content'
```

## Error Handling

All errors writeth to stderr with descriptive messages. Exit codes indicateth error category. Non-zero exit code always indicateth failure.

## Performance Notes

- `send`: Non-blocking (returns after routing to mailbox)
- `receive`: Blocking with configurable timeout (use --no-block for polling)
- `trace`: May be slow for large correlation chains (indexes recommended)
- `flows`: Scans message history (limit results for performance)

## Backward Compatibility

CLI flag changes followeth semantic versioning:
- New flags: MINOR version bump
- Flag removal/rename: MAJOR version bump
- Output format changes: MAJOR version bump (JSON schema)
- Human format changes: MINOR version bump (not guaranteed stable)

# Observer CLI Contract

**Package**: `observer/cmd`
**Binary**: `wire-observer`

## Overview

CLI interface for attaching observers to actors, viewing message lifecycle events, and accessing structured logs. Enableth observability without modifying actor behavior.

## Global Flags

```text
--format <json|human>    Output format (default: human)
--help, -h               Show help message
--version, -v            Show version information
```

## Commands

### attach

Attacheth an observer to one or more actors to monitor message events.

**Usage**:
```bash
wire-observer attach --actors <ids> --type <observer-type> [flags]
```

**Flags**:
```text
--actors <ids>           Comma-separated actor IDs (required)
--type <type>            Observer type: logger|custom (required)
--events <types>         Comma-separated event types to monitor (default: all)
                         Options: sent,received,processed,error
--filter <expression>    Filter expression (e.g., "correlation_id=trace-123")
--output <path>          Output file for logs (default: stdout)
--structured             Use JSON structured logging (default: true)
```

**Output** (stdout, --format=json):
```json
{
  "status": "attached",
  "observer": {
    "id": "obs-uuid",
    "type": "logger",
    "actors": ["actor-1", "actor-2"],
    "events": ["sent", "received", "processed", "error"],
    "attached_at": "2025-11-19T13:10:00Z"
  }
}
```

**Output** (stdout, --format=human):
```text
Observer attached successfully
ID: obs-uuid
Type: logger
Actors: actor-1, actor-2
Events: sent, received, processed, error
Attached: 2025-11-19T13:10:00Z
```

**Errors** (stderr):
```text
Error: actor not found: actor-1
Error: invalid observer type: unknown
Error: invalid event type: invalid-event
Error: cannot create output file: /invalid/path
```

**Exit Codes**:
- `0`: Success
- `1`: Actor not found
- `2`: Invalid observer type
- `3`: Invalid filter expression
- `4`: Output file error

---

### detach

Detacheth an observer from actors.

**Usage**:
```bash
wire-observer detach <observer-id>
```

**Output** (stdout, --format=json):
```json
{
  "status": "detached",
  "observer_id": "obs-uuid",
  "events_captured": 150,
  "duration_seconds": 300
}
```

**Output** (stdout, --format=human):
```text
Observer detached successfully
ID: obs-uuid
Events captured: 150
Duration: 5m0s
```

**Errors** (stderr):
```text
Error: observer not found: obs-uuid
```

**Exit Codes**:
- `0`: Success
- `1`: Observer not found

---

### list

Listeth all active observers.

**Usage**:
```bash
wire-observer list [flags]
```

**Flags**:
```text
--actor <actor-id>       Filter by actor ID
```

**Output** (stdout, --format=json):
```json
{
  "observers": [
    {
      "id": "obs-uuid-1",
      "type": "logger",
      "actors": ["actor-1", "actor-2"],
      "events": ["sent", "received"],
      "events_captured": 50,
      "attached_at": "2025-11-19T13:10:00Z"
    },
    {
      "id": "obs-uuid-2",
      "type": "custom",
      "actors": ["actor-3"],
      "events": ["processed", "error"],
      "events_captured": 10,
      "attached_at": "2025-11-19T13:15:00Z"
    }
  ],
  "total": 2
}
```

**Output** (stdout, --format=human):
```text
Active Observers (2 total)

obs-uuid-1 (logger)
  Actors: actor-1, actor-2
  Events: sent, received
  Captured: 50 events
  Attached: 2025-11-19T13:10:00Z

obs-uuid-2 (custom)
  Actors: actor-3
  Events: processed, error
  Captured: 10 events
  Attached: 2025-11-19T13:15:00Z
```

**Exit Codes**:
- `0`: Success

---

### watch

Watcheth live message events in real-time (streaming output).

**Usage**:
```bash
wire-observer watch --actors <ids> [flags]
```

**Flags**:
```text
--actors <ids>           Comma-separated actor IDs (required)
--events <types>         Event types to watch (default: all)
--filter <expression>    Filter expression
--follow, -f             Follow mode (continuous streaming)
```

**Output** (stdout, --format=json, streaming):
```json
{"event":"message_sent","timestamp":"2025-11-19T13:20:00Z","actor_id":"actor-1","message_id":"msg-1","sender":"actor-1","recipient":"actor-2","correlation_id":"trace-1"}
{"event":"message_received","timestamp":"2025-11-19T13:20:01Z","actor_id":"actor-2","message_id":"msg-1","sender":"actor-1","correlation_id":"trace-1"}
{"event":"message_processed","timestamp":"2025-11-19T13:20:02Z","actor_id":"actor-2","message_id":"msg-1","correlation_id":"trace-1"}
```

**Output** (stdout, --format=human, streaming):
```text
[13:20:00] MESSAGE_SENT actor-1 → actor-2 (msg-1) trace-1
[13:20:01] MESSAGE_RECEIVED actor-2 ← actor-1 (msg-1) trace-1
[13:20:02] MESSAGE_PROCESSED actor-2 (msg-1) trace-1
```

**Errors** (stderr):
```text
Error: actor not found: actor-1
Error: invalid filter expression: bad-syntax
```

**Exit Codes**:
- `0`: Success (Ctrl+C to exit follow mode)
- `1`: Actor not found
- `2`: Invalid filter

---

### logs

Queryeth structured logs from file or stdout.

**Usage**:
```bash
wire-observer logs [flags]
```

**Flags**:
```text
--file <path>            Log file path (default: system default)
--since <timestamp>      Show logs since timestamp
--until <timestamp>      Show logs until timestamp
--correlation-id <id>    Filter by correlation ID
--actor <id>             Filter by actor ID
--event <type>           Filter by event type
--limit <int>            Limit number of entries (default: 100)
--tail <int>             Show last N entries
```

**Output** (stdout, --format=json):
```json
{
  "logs": [
    {
      "timestamp": "2025-11-19T13:20:00Z",
      "event": "message_sent",
      "actor_id": "actor-1",
      "message_id": "msg-1",
      "correlation_id": "trace-1",
      "sender": "actor-1",
      "recipient": "actor-2"
    },
    {
      "timestamp": "2025-11-19T13:20:01Z",
      "event": "message_received",
      "actor_id": "actor-2",
      "message_id": "msg-1",
      "correlation_id": "trace-1",
      "sender": "actor-1"
    }
  ],
  "total": 2,
  "limit": 100
}
```

**Output** (stdout, --format=human):
```text
Structured Logs (2 entries)

[13:20:00] MESSAGE_SENT
  Actor: actor-1
  Message: msg-1
  Sender: actor-1 → actor-2
  Correlation: trace-1

[13:20:01] MESSAGE_RECEIVED
  Actor: actor-2
  Message: msg-1
  Sender: actor-1
  Correlation: trace-1
```

**Errors** (stderr):
```text
Error: log file not found: /invalid/path
Error: invalid timestamp format: not-a-date
```

**Exit Codes**:
- `0`: Success
- `1`: File not found
- `2`: Invalid arguments

---

### stats

Showeth statistics from observed message events.

**Usage**:
```bash
wire-observer stats [flags]
```

**Flags**:
```text
--since <timestamp>      Stats since timestamp (default: last 1 hour)
--actors <ids>           Filter by actor IDs
```

**Output** (stdout, --format=json):
```json
{
  "period": {
    "start": "2025-11-19T12:20:00Z",
    "end": "2025-11-19T13:20:00Z",
    "duration_seconds": 3600
  },
  "statistics": {
    "total_messages": 1000,
    "messages_sent": 500,
    "messages_received": 500,
    "messages_processed": 480,
    "errors": 20,
    "avg_latency_ms": 15,
    "p95_latency_ms": 45,
    "p99_latency_ms": 80
  },
  "by_actor": {
    "actor-1": {"sent": 200, "received": 150, "processed": 145},
    "actor-2": {"sent": 300, "received": 350, "processed": 335}
  }
}
```

**Output** (stdout, --format=human):
```text
Message Statistics (last 1 hour)
Period: 2025-11-19 12:20:00 - 13:20:00

Overall
  Total messages: 1000
  Sent: 500
  Received: 500
  Processed: 480
  Errors: 20

Latency
  Average: 15ms
  P95: 45ms
  P99: 80ms

By Actor
  actor-1: 200 sent, 150 received, 145 processed
  actor-2: 300 sent, 350 received, 335 processed
```

**Exit Codes**:
- `0`: Success

---

## Environment Variables

```text
WIRE_OBSERVER_SYSTEM_URL     URL of actor system (default: localhost)
WIRE_OBSERVER_DEFAULT_FORMAT Default output format (json|human)
WIRE_OBSERVER_LOG_PATH       Default log file path
WIRE_OBSERVER_STRUCTURED     Enable structured logging (default: true)
```

## Configuration File Format

**Path**: `~/.wire/observer-config.json`

```json
{
  "default_log_path": "~/.wire/logs/observer.log",
  "structured_logging": true,
  "default_events": ["sent", "received", "processed", "error"],
  "format": "json",
  "buffer_size": 1000
}
```

## Examples

### Attach logger observer to actors
```bash
wire-observer attach --actors actor-1,actor-2 --type logger --events sent,received
```

### Watch live message events
```bash
wire-observer watch --actors actor-1 --follow
```

### Query logs with correlation ID
```bash
wire-observer logs --correlation-id trace-123 --format json
```

### View statistics
```bash
wire-observer stats --since 2025-11-19T12:00:00Z --actors actor-1,actor-2
```

### Tail recent log entries
```bash
wire-observer logs --tail 50 --format human
```

### Pipe logs to jq for analysis
```bash
wire-observer logs --format json --limit 1000 | \
  jq '[.logs[] | select(.event=="error")] | length'
```

### Detach observer
```bash
wire-observer detach obs-uuid-123
```

## Event Schema

All events followeth this JSON structure:

```json
{
  "timestamp": "RFC3339 timestamp",
  "event": "sent|received|processed|error",
  "actor_id": "string",
  "message_id": "string",
  "correlation_id": "string",
  "sender": "string (for sent/received events)",
  "recipient": "string (for sent events)",
  "error": "string (for error events)",
  "latency_ms": "number (for processed events)"
}
```

## Error Handling

All errors writeth to stderr with descriptive messages. Exit codes indicateth error category. Non-zero exit code always indicateth failure.

## Performance Notes

- Observers run asynchronously to avoid blocking message delivery
- Structured logs buffered and flushed periodically
- Watch mode may fall behind under high message volume
- Log file rotation recommended for long-running observers

## Backward Compatibility

CLI flag changes followeth semantic versioning:
- New flags: MINOR version bump
- Flag removal/rename: MAJOR version bump
- Output format changes: MAJOR version bump (JSON schema)
- Human format changes: MINOR version bump (not guaranteed stable)
- Event schema changes: MAJOR version bump

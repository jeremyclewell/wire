# Actor CLI Contract

**Package**: `actor/cmd`
**Binary**: `wire-actor`

## Overview

CLI interface for actor lifecycle management operations. All commands followeth text I/O conventions: stdin/args for input, stdout for success output, stderr for errors.

## Global Flags

```text
--format <json|human>    Output format (default: human)
--help, -h               Show help message
--version, -v            Show version information
```

## Commands

### create

Createth a new actor with specified identifier and configuration.

**Usage**:
```bash
wire-actor create <actor-id> [flags]
```

**Flags**:
```text
--protocols <versions>      Comma-separated protocol versions (default: "1.0.0")
--mailbox-size <int>        Mailbox buffer size (default: 100)
--version <semver>          Actor implementation version (default: "1.0.0")
--metadata <key=value>      Additional metadata (repeatable)
--behaviors <names>         Comma-separated behavior names (default: none)
```

**Input** (stdin, optional):
```json
{
  "id": "actor-1",
  "protocols": ["1.2.0", "1.1.0"],
  "mailbox_size": 100,
  "version": "1.0.0",
  "metadata": {"role": "coordinator"},
  "behaviors": ["logging", "validation"]
}
```

**Output** (stdout, --format=json):
```json
{
  "status": "created",
  "actor": {
    "id": "actor-1",
    "state": "created",
    "protocols": ["1.2.0", "1.1.0"],
    "version": "1.0.0",
    "created_at": "2025-11-19T12:34:56Z"
  }
}
```

**Output** (stdout, --format=human):
```text
Actor created successfully
ID: actor-1
State: created
Protocols: 1.2.0, 1.1.0
Version: 1.0.0
Created: 2025-11-19T12:34:56Z
```

**Errors** (stderr):
```text
Error: actor ID already exists: actor-1
Error: invalid protocol version: not-a-version
Error: mailbox size must be positive: -1
```

**Exit Codes**:
- `0`: Success
- `1`: Invalid arguments
- `2`: Actor already exists
- `3`: Configuration error

---

### start

Starteth an actor to begin processing messages from mailbox.

**Usage**:
```bash
wire-actor start <actor-id>
```

**Output** (stdout, --format=json):
```json
{
  "status": "started",
  "actor_id": "actor-1",
  "state": "active",
  "timestamp": "2025-11-19T12:35:00Z"
}
```

**Output** (stdout, --format=human):
```text
Actor started successfully
ID: actor-1
State: active
```

**Errors** (stderr):
```text
Error: actor not found: actor-1
Error: actor already running: actor-1
```

**Exit Codes**:
- `0`: Success
- `1`: Actor not found
- `2`: Actor already running
- `3`: Start failed

---

### stop

Stoppeth an actor gracefully, closing mailbox and terminating goroutine.

**Usage**:
```bash
wire-actor stop <actor-id> [flags]
```

**Flags**:
```text
--timeout <duration>    Grace period before forceful shutdown (default: 30s)
--force                 Forceful immediate shutdown
```

**Output** (stdout, --format=json):
```json
{
  "status": "stopped",
  "actor_id": "actor-1",
  "state": "shutdown",
  "messages_processed": 42,
  "timestamp": "2025-11-19T12:36:00Z"
}
```

**Output** (stdout, --format=human):
```text
Actor stopped successfully
ID: actor-1
State: shutdown
Messages processed: 42
```

**Errors** (stderr):
```text
Error: actor not found: actor-1
Error: shutdown timeout exceeded, force stopping
```

**Exit Codes**:
- `0`: Success
- `1`: Actor not found
- `2`: Timeout (if force applied afterward, still returns 0)

---

### status

Showeth current status and state of an actor.

**Usage**:
```bash
wire-actor status <actor-id>
```

**Output** (stdout, --format=json):
```json
{
  "actor": {
    "id": "actor-1",
    "state": "active",
    "version": "1.0.0",
    "protocols": ["1.2.0", "1.1.0"],
    "mailbox_size": 100,
    "mailbox_length": 5,
    "messages_sent": 10,
    "messages_received": 15,
    "behaviors": ["logging", "validation"],
    "metadata": {"role": "coordinator"},
    "created_at": "2025-11-19T12:34:56Z",
    "uptime_seconds": 125
  }
}
```

**Output** (stdout, --format=human):
```text
Actor Status
ID: actor-1
State: active
Version: 1.0.0
Protocols: 1.2.0, 1.1.0
Mailbox: 5/100 messages
Messages sent: 10
Messages received: 15
Behaviors: logging, validation
Uptime: 2m5s
```

**Errors** (stderr):
```text
Error: actor not found: actor-1
```

**Exit Codes**:
- `0`: Success
- `1`: Actor not found

---

### list

Listeth all actors in the system with their states.

**Usage**:
```bash
wire-actor list [flags]
```

**Flags**:
```text
--state <state>         Filter by state (created|active|paused|shutdown)
--protocol <version>    Filter by supported protocol version
```

**Output** (stdout, --format=json):
```json
{
  "actors": [
    {
      "id": "actor-1",
      "state": "active",
      "version": "1.0.0",
      "mailbox_length": 5,
      "uptime_seconds": 125
    },
    {
      "id": "actor-2",
      "state": "active",
      "version": "1.0.0",
      "mailbox_length": 0,
      "uptime_seconds": 100
    }
  ],
  "total": 2
}
```

**Output** (stdout, --format=human):
```text
Actors (2 total)
ID         State    Version  Mailbox  Uptime
actor-1    active   1.0.0    5/100    2m5s
actor-2    active   1.0.0    0/100    1m40s
```

**Exit Codes**:
- `0`: Success (even if no actors found)

---

### history

Showeth message history for an actor.

**Usage**:
```bash
wire-actor history <actor-id> [flags]
```

**Flags**:
```text
--limit <int>           Number of messages to show (default: 100)
--since <timestamp>     Show messages since timestamp (RFC3339 format)
--direction <in|out|all> Filter by direction (default: all)
```

**Output** (stdout, --format=json):
```json
{
  "actor_id": "actor-1",
  "messages": [
    {
      "id": "msg-uuid-1",
      "direction": "received",
      "sender_id": "actor-2",
      "content": "Hello",
      "timestamp": "2025-11-19T12:35:10Z",
      "correlation_id": "trace-1"
    },
    {
      "id": "msg-uuid-2",
      "direction": "sent",
      "recipient_id": "actor-3",
      "content": "Hello back",
      "timestamp": "2025-11-19T12:35:15Z",
      "correlation_id": "trace-1"
    }
  ],
  "total": 2,
  "limit": 100
}
```

**Output** (stdout, --format=human):
```text
Message History for actor-1 (2 messages)

[12:35:10] RECEIVED from actor-2 (msg-uuid-1)
Content: Hello
Correlation: trace-1

[12:35:15] SENT to actor-3 (msg-uuid-2)
Content: Hello back
Correlation: trace-1
```

**Errors** (stderr):
```text
Error: actor not found: actor-1
Error: invalid timestamp format: not-a-date
```

**Exit Codes**:
- `0`: Success
- `1`: Actor not found
- `2`: Invalid arguments

---

## Environment Variables

```text
WIRE_ACTOR_SYSTEM_URL    URL of actor system (default: localhost)
WIRE_ACTOR_DEFAULT_FORMAT  Default output format (json|human)
WIRE_ACTOR_CONFIG_FILE     Path to config file
```

## Configuration File Format

**Path**: `~/.wire/actor-config.json`

```json
{
  "default_mailbox_size": 100,
  "default_protocols": ["1.0.0"],
  "default_behaviors": [],
  "format": "human",
  "persistence_enabled": false,
  "persistence_path": "~/.wire/actor-state"
}
```

## Examples

### Create and start an actor
```bash
# Create actor with default settings
wire-actor create my-actor --protocols "1.2.0,1.1.0"

# Start the actor
wire-actor start my-actor

# Check status
wire-actor status my-actor
```

### Create actor from JSON config
```bash
cat config.json | wire-actor create --format json
```

### List all active actors
```bash
wire-actor list --state active --format json
```

### View message history
```bash
wire-actor history my-actor --limit 50 --direction received
```

### Stop actor gracefully
```bash
wire-actor stop my-actor --timeout 60s
```

## Error Handling

All errors writeth to stderr with descriptive messages. Exit codes indicateth error category (see individual commands). Non-zero exit code always indicateth failure.

## Backward Compatibility

CLI flag changes followeth semantic versioning:
- New flags: MINOR version bump
- Flag removal/rename: MAJOR version bump
- Output format changes: MAJOR version bump (JSON schema)
- Human format changes: MINOR version bump (not guaranteed stable)

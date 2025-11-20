# Protocol CLI Contract

**Package**: `protocol/cmd`
**Binary**: `wire-protocol`

## Overview

CLI interface for protocol versioning and negotiation operations. Manageth protocol definitions, version compatibility, and negotiation status.

## Global Flags

```text
--format <json|human>    Output format (default: human)
--help, -h               Show help message
--version, -v            Show version information
```

## Commands

### register

Registereth a new protocol version with format rules and capabilities.

**Usage**:
```bash
wire-protocol register --name <protocol-name> --version <semver> [flags]
```

**Flags**:
```text
--name <string>          Protocol name (required)
--version <semver>       Protocol version (required, format: MAJOR.MINOR.BUILD)
--capabilities <list>    Comma-separated capabilities (e.g., "compression,encryption")
--format-rules <path>    Path to JSON schema file for format rules
```

**Input** (stdin, JSON schema for format rules):
```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "properties": {
    "content": {"type": "string", "maxLength": 1048576},
    "headers": {"type": "object"}
  },
  "required": ["content"]
}
```

**Output** (stdout, --format=json):
```json
{
  "status": "registered",
  "protocol": {
    "name": "wire-protocol",
    "version": "1.2.0",
    "capabilities": ["compression", "encryption"],
    "registered_at": "2025-11-19T13:00:00Z"
  }
}
```

**Output** (stdout, --format=human):
```text
Protocol registered successfully
Name: wire-protocol
Version: 1.2.0
Capabilities: compression, encryption
Registered: 2025-11-19T13:00:00Z
```

**Errors** (stderr):
```text
Error: protocol version already exists: wire-protocol@1.2.0
Error: invalid semantic version: not-a-version
Error: invalid format rules JSON schema
```

**Exit Codes**:
- `0`: Success
- `1`: Invalid arguments
- `2`: Protocol already exists
- `3`: Invalid format rules

---

### list

Listeth all registered protocol versions.

**Usage**:
```bash
wire-protocol list [flags]
```

**Flags**:
```text
--name <string>          Filter by protocol name
```

**Output** (stdout, --format=json):
```json
{
  "protocols": [
    {
      "name": "wire-protocol",
      "version": "1.2.0",
      "capabilities": ["compression", "encryption"],
      "registered_at": "2025-11-19T13:00:00Z"
    },
    {
      "name": "wire-protocol",
      "version": "1.1.0",
      "capabilities": ["compression"],
      "registered_at": "2025-11-18T10:00:00Z"
    },
    {
      "name": "wire-protocol",
      "version": "1.0.0",
      "capabilities": [],
      "registered_at": "2025-11-17T09:00:00Z"
    }
  ],
  "total": 3
}
```

**Output** (stdout, --format=human):
```text
Registered Protocols (3 total)

wire-protocol@1.2.0
  Capabilities: compression, encryption
  Registered: 2025-11-19T13:00:00Z

wire-protocol@1.1.0
  Capabilities: compression
  Registered: 2025-11-18T10:00:00Z

wire-protocol@1.0.0
  Capabilities: none
  Registered: 2025-11-17T09:00:00Z
```

**Exit Codes**:
- `0`: Success

---

### negotiate

Negotiateth protocol version betwixt two actors (simulate negotiation).

**Usage**:
```bash
wire-protocol negotiate --actor-a <id> --actor-b <id>
```

**Flags**:
```text
--actor-a <actor-id>     First actor ID (required)
--actor-b <actor-id>     Second actor ID (required)
--force                  Force re-negotiation (ignore cache)
```

**Output** (stdout, --format=json):
```json
{
  "status": "negotiated",
  "actor_a": {
    "id": "actor-1",
    "supported": ["1.2.0", "1.1.0", "1.0.0"]
  },
  "actor_b": {
    "id": "actor-2",
    "supported": ["1.3.0", "1.2.0", "1.1.0"]
  },
  "negotiated_version": "1.2.0",
  "negotiation_time_ms": 5
}
```

**Output** (stdout, --format=human):
```text
Protocol Negotiation

Actor A (actor-1)
  Supported: 1.2.0, 1.1.0, 1.0.0

Actor B (actor-2)
  Supported: 1.3.0, 1.2.0, 1.1.0

Negotiated Version: 1.2.0
Negotiation Time: 5ms
```

**Output** (stdout, incompatible):
```json
{
  "status": "failed",
  "actor_a": {
    "id": "actor-1",
    "supported": ["2.0.0"]
  },
  "actor_b": {
    "id": "actor-2",
    "supported": ["1.0.0"]
  },
  "error": "no compatible protocol versions (MAJOR mismatch)"
}
```

**Errors** (stderr):
```text
Error: actor not found: actor-1
Error: no compatible protocol versions (MAJOR mismatch)
```

**Exit Codes**:
- `0`: Success (negotiation succeeded)
- `1`: Actor not found
- `2`: Negotiation failed (incompatible)

---

### compat

Checketh compatibility betwixt two protocol versions.

**Usage**:
```bash
wire-protocol compat <version-1> <version-2>
```

**Output** (stdout, --format=json):
```json
{
  "version_1": "1.2.0",
  "version_2": "1.3.0",
  "compatible": true,
  "reason": "Same MAJOR version, MINOR versions compatible"
}
```

**Output** (stdout, --format=human):
```text
Compatibility Check

Version 1: 1.2.0
Version 2: 1.3.0
Compatible: YES
Reason: Same MAJOR version, MINOR versions compatible
```

**Output** (stdout, incompatible):
```json
{
  "version_1": "1.0.0",
  "version_2": "2.0.0",
  "compatible": false,
  "reason": "MAJOR version mismatch (1 != 2)"
}
```

**Errors** (stderr):
```text
Error: invalid version format: not-a-version
```

**Exit Codes**:
- `0`: Compatible
- `1`: Incompatible
- `2`: Invalid version format

---

### cache

Manageth protocol negotiation cache (view, clear).

**Usage**:
```bash
wire-protocol cache <subcommand>
```

**Subcommands**:
- `show`: Show cached negotiation results
- `clear`: Clear negotiation cache
- `stats`: Show cache statistics

#### cache show

**Output** (stdout, --format=json):
```json
{
  "cache_entries": [
    {
      "actor_a": "actor-1",
      "actor_b": "actor-2",
      "negotiated_version": "1.2.0",
      "cached_at": "2025-11-19T13:05:00Z",
      "hit_count": 42
    }
  ],
  "total_entries": 1
}
```

**Output** (stdout, --format=human):
```text
Protocol Negotiation Cache (1 entry)

actor-1 ↔ actor-2
  Version: 1.2.0
  Cached: 2025-11-19T13:05:00Z
  Hits: 42
```

#### cache clear

**Output** (stdout, --format=json):
```json
{
  "status": "cleared",
  "entries_removed": 5
}
```

**Output** (stdout, --format=human):
```text
Cache cleared
Entries removed: 5
```

#### cache stats

**Output** (stdout, --format=json):
```json
{
  "total_entries": 5,
  "total_hits": 150,
  "total_misses": 10,
  "hit_rate": 0.9375,
  "cache_size_bytes": 1024
}
```

**Exit Codes**:
- `0`: Success

---

### schema

Showeth format rules JSON schema for a protocol version.

**Usage**:
```bash
wire-protocol schema <protocol-name> <version>
```

**Output** (stdout, JSON schema):
```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "properties": {
    "content": {
      "type": "string",
      "maxLength": 1048576
    },
    "headers": {
      "type": "object"
    }
  },
  "required": ["content"]
}
```

**Errors** (stderr):
```text
Error: protocol not found: unknown-protocol@1.0.0
```

**Exit Codes**:
- `0`: Success
- `1`: Protocol not found

---

## Environment Variables

```text
WIRE_PROTOCOL_SYSTEM_URL     URL of actor system (default: localhost)
WIRE_PROTOCOL_DEFAULT_FORMAT Default output format (json|human)
WIRE_PROTOCOL_CACHE_TTL      Cache TTL in seconds (default: 3600)
```

## Configuration File Format

**Path**: `~/.wire/protocol-config.json`

```json
{
  "default_protocol": "wire-protocol",
  "default_version": "1.0.0",
  "cache_enabled": true,
  "cache_ttl_seconds": 3600,
  "format": "human"
}
```

## Examples

### Register a new protocol version
```bash
cat format-rules.json | wire-protocol register \
  --name wire-protocol \
  --version 1.3.0 \
  --capabilities compression,encryption
```

### List all protocol versions
```bash
wire-protocol list --format json
```

### Negotiate protocol betwixt actors
```bash
wire-protocol negotiate --actor-a actor-1 --actor-b actor-2
```

### Check version compatibility
```bash
wire-protocol compat 1.2.0 1.3.0
```

### View negotiation cache
```bash
wire-protocol cache show
```

### Clear negotiation cache
```bash
wire-protocol cache clear
```

### Get protocol format schema
```bash
wire-protocol schema wire-protocol 1.2.0 | jq .
```

## Error Handling

All errors writeth to stderr with descriptive messages. Exit codes indicateth error category. Non-zero exit code always indicateth failure.

## Backward Compatibility

CLI flag changes followeth semantic versioning:
- New flags: MINOR version bump
- Flag removal/rename: MAJOR version bump
- Output format changes: MAJOR version bump (JSON schema)
- Human format changes: MINOR version bump (not guaranteed stable)

## Performance Notes

- Protocol registration: O(1) in-memory operation
- Negotiation: O(n*m) where n,m = number of supported versions per actor
- Cache: O(1) lookup by actor pair
- Cache stats: O(n) where n = number of cache entries

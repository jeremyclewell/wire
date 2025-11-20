# Research & Technical Decisions: Wire Framework

**Feature**: Wire Framework (001-wire-framework)
**Date**: 2025-11-19

## Overview

This document captureth the research and technical decisions made for the Wire Framework implementation. All decisions align with the library-first, CLI-driven, test-first architecture specified in the feature requirements.

## Key Technical Decisions

### Decision 1: Programming Language - Go 1.21+

**Rationale**:
- Excellent concurrency primitives (goroutines, channels) for actor-based systems
- Strong standard library minimizeth external dependencies (YAGNI principle)
- Native support for cross-platform CLI development
- Fast compilation and execution for performance targets (<100ms latency)
- Built-in testing framework with table-driven test support
- Static typing with interfaces enableth clean separation of concerns

**Alternatives Considered**:
- **Rust**: More complex for rapid development, steeper learning curve, harder CLI ergonomics
- **Python**: Too slow for <100ms latency targets, lacks strong typing for protocol safety
- **Erlang/Elixir**: Perfect for actors but limits CLI integration and general-purpose usage

### Decision 2: Actor Implementation Pattern - Goroutine + Channel Model

**Rationale**:
- Each actor runneth as goroutine with dedicated message channel
- Leverageth Go's native concurrency without external actor frameworks
- Simple mental model: actor = goroutine + mailbox (channel)
- Easy backpressure via buffered channels
- No external dependencies (YAGNI)

**Alternatives Considered**:
- **External actor framework** (Protoactor-go, Hollywood): Adds unnecessary complexity and dependencies
- **Thread pool model**: Harder to reason about actor isolation and message ordering

### Decision 3: Message Format - Text with JSON Serialization

**Rationale**:
- Text-first per constitutional requirements
- JSON for structured data (native Go encoding/json support)
- Human-readable for debugging and CLI I/O
- Stdin/stdout compatible for UNIX composition
- Correlation IDs as text fields for tracing

**Alternatives Considered**:
- **Protocol Buffers**: Binary format violates text-first principle
- **MessagePack**: Not human-readable, adds dependency
- **Plain text only**: Insufficient structure for complex message metadata

### Decision 4: Protocol Negotiation - Capability Advertisement + Semantic Versioning

**Rationale**:
- Actors advertise supported protocol versions on connection
- Framework selecteth highest common version (MAJOR must match)
- Simple negotiation: version list exchange → intersection → select max
- Semantic versioning (MAJOR.MINOR.BUILD) clear for breaking changes
- No complex negotiation state machine (YAGNI)

**Alternatives Considered**:
- **Content negotiation** (HTTP-style): Too complex for actor-to-actor communication
- **Single version only**: Preventeth gradual system evolution

### Decision 5: Behavior Composition - Middleware Chain Pattern

**Rationale**:
- Behaviors as middleware: `func(Message, Next) Message`
- Composed into chain: B1 → B2 → B3 → Handler
- Each behavior can modify, reject, or pass message
- Similar to HTTP middleware (familiar pattern)
- Easy to test behaviors in isolation

**Alternatives Considered**:
- **Aspect-Oriented Programming**: Too complex, requireth code generation
- **Inheritance-based**: Against Go idioms, harder to compose dynamically

### Decision 6: Observability - Observer Pattern + Structured Logging

**Rationale**:
- Observers attach to actors via interface
- Events emitted at message lifecycle points (sent, received, processed)
- Structured logs as JSON to stdout/file
- Correlation IDs propagate through message chains
- Observers run asynchronously to avoid blocking delivery

**Alternatives Considered**:
- **Tracing framework** (OpenTelemetry): Premature complexity, external dependency
- **Built-in logging only**: Insufficient for programmatic observation

### Decision 7: Testing Strategy - Table-Driven Tests + Test Harness

**Rationale**:
- Go idiom: table-driven tests for unit tests
- Test harness library provideth mock actors, assertions
- Integration tests use real actors in isolated environments
- Contract tests verify CLI I/O formats (JSON + human-readable)
- Test isolation via separate test actor systems

**Alternatives Considered**:
- **BDD framework**: Adds dependency, less idiomatic in Go
- **Custom test runner**: Unnecessary, `go test` sufficient

### Decision 8: CLI Architecture - Cobra-Free Standard Lib Approach

**Rationale**:
- Use standard `flag` package (no external dependencies)
- Each library package hath cmd/ subdirectory with main.go
- Text I/O: stdin for input, stdout for success, stderr for errors
- Support `--format=json` and `--format=human` flags
- Exit codes: 0 success, 1+ errors

**Alternatives Considered**:
- **Cobra framework**: Popular but adds dependency against YAGNI
- **Custom CLI parser**: Reinventing wheel, flag package sufficient

### Decision 9: Storage - In-Memory Primary + Optional File Persistence

**Rationale**:
- Primary storage: in-memory maps/slices for actor state and message history
- Optional persistence: simple file-based append-only log
- No database dependency (YAGNI for initial version)
- Acceptable for hundreds to thousands of actors
- Replay from file log on restart

**Alternatives Considered**:
- **Database** (PostgreSQL, SQLite): Premature optimization, adds complexity
- **Memory-only**: Lose message history on restart, poor debuggability

### Decision 10: Error Handling - Explicit Errors + Supervision

**Rationale**:
- Go idiom: explicit error returns (`result, error`)
- Actor errors logged and propagated to supervisor
- Supervisor can restart failed actors (simple supervision tree)
- No panic recovery for business logic (fail fast)

**Alternatives Considered**:
- **Exception-based**: Not available in Go
- **Result types**: Verbose in Go without generics, error return standard

## Architecture Patterns

### Layered Architecture

```text
┌─────────────────────────────────────────┐
│   Application Layer (Examples, Apps)    │
│   - Uses framework libraries             │
│   - Implements domain-specific actors    │
└─────────────────────────────────────────┘
            ↓ uses
┌─────────────────────────────────────────┐
│   Framework Layer (Core Libraries)       │
│   - actor/     : Actor lifecycle         │
│   - message/   : Message passing         │
│   - protocol/  : Protocol negotiation    │
│   - behavior/  : Behavior composition    │
│   - observer/  : Observability           │
│   - version/   : Versioning              │
│   - testutil/  : Test utilities          │
└─────────────────────────────────────────┘
            ↓ uses
┌─────────────────────────────────────────┐
│   Platform Layer (Go Standard Library)  │
│   - goroutines, channels                 │
│   - encoding/json                        │
│   - testing                              │
│   - flag, fmt, io                        │
└─────────────────────────────────────────┘
```

### Concurrency Model

- **Goroutine per actor**: Each actor runneth in own goroutine
- **Channel mailbox**: Buffered channel as message queue
- **Select for multiplexing**: Handle multiple channels (messages, control signals)
- **Context for cancellation**: Propagate shutdown signals
- **Sync primitives**: Minimal mutex usage (mostly channel communication)

### Message Flow

```text
Sender Actor
    ↓ Send(msg)
Message Router
    ↓ Route(msg, protocol)
Protocol Negotiation (if needed)
    ↓
Behavior Chain (B1 → B2 → B3)
    ↓
Recipient Actor Mailbox (channel)
    ↓
Actor Message Handler
    ↓
Observers (async notification)
```

## Performance Considerations

### Target Metrics
- Message delivery latency: <100ms (local actors)
- Concurrent actors: 1,000+ without degradation
- Protocol negotiation: <1 second
- Observer overhead: <10ms per message

### Optimization Strategy
1. Start simple with goroutine-per-actor
2. Profile with `pprof` when performance issues arise
3. Optimize hot paths identified by profiling
4. Consider actor pooling only if goroutine overhead becomes issue
5. Use buffered channels to reduce blocking

### Scalability Limits
- Single-process: ~10k actors (goroutine overhead ~2KB each = 20MB)
- Network extension (future): Distributed actors across machines
- Current scope: Hundreds to thousands of actors (spec requirement)

## Testing Strategy

### Unit Tests
- Each package hath `_test.go` files
- Table-driven tests for behavior variations
- Mock interfaces for dependencies
- Target: >80% code coverage

### Contract Tests
- Verify CLI I/O contracts (JSON + human formats)
- Test each CLI command's stdin/stdout/stderr behavior
- Validate exit codes

### Integration Tests
- End-to-end scenarios from spec.md user stories
- Real actors communicating in test environment
- Protocol negotiation across versions
- Behavior composition chains

### Test Isolation
- Each test createth independent actor system
- No shared state betwixt tests
- Cleanup goroutines and channels after tests

## Open Questions Resolved

### Q1: Distributed actors from day one?
**Decision**: No, start with single-process. Network extension can be added later without breaking existing APIs. This followeth YAGNI and delivereth value faster.

### Q2: Target programming language?
**Decision**: Go 1.21+ (see Decision 1 above).

### Q3: Message persistence mandatory or optional?
**Decision**: Optional. In-memory primary with file-based persistence as opt-in feature. Simple, performant, sufficient for target scale.

## References

- Go Concurrency Patterns: https://go.dev/talks/2012/concurrency.slide
- Effective Go: https://go.dev/doc/effective_go
- Actor Model: Hewitt, Meijer, Szyperski (1973)
- Semantic Versioning: https://semver.org/
- UNIX Philosophy: Text streams, composability, simplicity

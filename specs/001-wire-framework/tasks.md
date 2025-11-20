# Tasks: Wire Framework

**Input**: Design documents from `/specs/001-wire-framework/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Tests are REQUIRED per spec.md User Story 6 (P1) - Test-First Development Support is non-negotiable

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

Based on plan.md structure: Go module at `wire/` with library-first architecture. Each package hath its own directory with cmd/ subdirectory for CLI.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [ ] T001 Create wire/ directory and initialize Go module with go mod init github.com/user/wire
- [ ] T002 [P] Create package directories: wire/actor/, wire/message/, wire/protocol/, wire/behavior/, wire/observer/, wire/version/, wire/testutil/, wire/integration/
- [ ] T003 [P] Create CLI command directories: wire/actor/cmd/, wire/message/cmd/, wire/protocol/cmd/, wire/observer/cmd/, wire/version/cmd/
- [ ] T004 [P] Create examples directory: wire/examples/
- [ ] T005 [P] Create Makefile with targets for build, test, lint, format
- [ ] T006 [P] Configure .gitignore for Go (binaries, coverage files, vendor/)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [ ] T007 Implement Version type in wire/version/version.go (MAJOR.MINOR.BUILD semantic versioning)
- [ ] T008 [P] Implement Version.String() and Version.CompatibleWith() methods in wire/version/version.go
- [ ] T009 [P] Write unit tests for Version in wire/version/version_test.go
- [ ] T010 Implement Message type in wire/message/message.go (ID, SenderID, RecipientID, Content, ProtocolVersion, CorrelationID, Timestamp, Headers, ReplyTo)
- [ ] T011 [P] Implement message validation in wire/message/message.go (UUID generation, UTF-8 validation, size limits)
- [ ] T012 [P] Write unit tests for Message in wire/message/message_test.go
- [ ] T013 Implement ActorState enum in wire/actor/actor.go (Created, Active, Paused, Shutdown)
- [ ] T014 [P] Implement Actor type in wire/actor/actor.go (ID, State, Mailbox channel, SupportedProtocols, Behaviors, Version, Metadata, Supervisor, CreatedAt, Context)
- [ ] T015 [P] Write unit tests for Actor state in wire/actor/actor_test.go
- [ ] T016 Implement ActorSystem type in wire/actor/system.go (actor registry, message router, config, context, observers)
- [ ] T017 [P] Implement ActorSystem.CreateActor() and ActorSystem.Shutdown() in wire/actor/system.go
- [ ] T018 [P] Write unit tests for ActorSystem in wire/actor/system_test.go
- [ ] T019 Implement Protocol type in wire/protocol/protocol.go (Version, Name, FormatRules, Capabilities, CompatibleWith)
- [ ] T020 [P] Write unit tests for Protocol in wire/protocol/protocol_test.go
- [ ] T021 Implement testutil package with NewTestSystem() in wire/testutil/mock.go
- [ ] T022 [P] Implement test assertions in wire/testutil/assert.go (AssertMessageReceived, AssertEqual, AssertNoMessages)
- [ ] T023 [P] Implement test fixtures in wire/testutil/fixtures.go (mock actors, test messages)
- [ ] T024 [P] Write unit tests for testutil in wire/testutil/testutil_test.go

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Create Simple Actor System (Priority: P1) 🎯 MVP

**Goal**: Enable basic actor creation, message passing betwixt actors, and observable message flows

**Independent Test**: Create two actors, send text message from one to other, verify receipt and message history

### Tests for User Story 1 (TDD - REQUIRED)

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T025 [P] [US1] Contract test for actor creation in wire/integration/actor_creation_test.go
- [ ] T026 [P] [US1] Integration test for two-actor message exchange in wire/integration/basic_messaging_test.go
- [ ] T027 [P] [US1] Integration test for message history chronological order in wire/integration/message_history_test.go
- [ ] T028 [P] [US1] Integration test for message flow observation in wire/integration/message_flows_test.go

### Implementation for User Story 1

- [ ] T029 [P] [US1] Implement Actor.Start() goroutine with mailbox processing in wire/actor/lifecycle.go
- [ ] T030 [P] [US1] Implement Actor.Stop() with graceful shutdown in wire/actor/lifecycle.go
- [ ] T031 [US1] Write unit tests for actor lifecycle in wire/actor/lifecycle_test.go
- [ ] T032 [P] [US1] Implement Router type and Route() method in wire/message/router.go
- [ ] T033 [P] [US1] Implement message delivery with backpressure handling in wire/message/router.go
- [ ] T034 [US1] Write unit tests for Router in wire/message/router_test.go
- [ ] T035 [P] [US1] Implement message history storage (in-memory) in wire/message/history.go
- [ ] T036 [P] [US1] Implement GetHistory() with chronological ordering in wire/message/history.go
- [ ] T037 [US1] Write unit tests for message history in wire/message/history_test.go
- [ ] T038 [P] [US1] Implement MessageEvent types in wire/observer/events.go (MessageSent, MessageReceived, MessageProcessed)
- [ ] T039 [P] [US1] Implement basic Observer interface in wire/observer/observer.go
- [ ] T040 [US1] Write unit tests for Observer events in wire/observer/observer_test.go
- [ ] T041 [US1] Implement observer notification in Actor message processing loop in wire/actor/lifecycle.go
- [ ] T042 [US1] Verify all US1 tests pass and acceptance criteria met

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 - CLI-Based Actor Control (Priority: P1)

**Goal**: Enable CLI interaction with actors (create, send, query) in JSON and human-readable formats

**Independent Test**: Run CLI commands to create actor, send message, retrieve status in both output formats

### Tests for User Story 2 (TDD - REQUIRED)

- [ ] T043 [P] [US2] Contract test for wire-actor create command in wire/actor/cmd/actor_test.go
- [ ] T044 [P] [US2] Contract test for wire-actor start command in wire/actor/cmd/actor_test.go
- [ ] T045 [P] [US2] Contract test for wire-actor status command JSON output in wire/actor/cmd/actor_test.go
- [ ] T046 [P] [US2] Contract test for wire-message send command in wire/message/cmd/message_test.go
- [ ] T047 [P] [US2] Contract test for CLI error handling and exit codes in wire/integration/cli_errors_test.go

### Implementation for User Story 2

- [ ] T048 [P] [US2] Implement CLI flag parsing with standard flag package in wire/actor/cmd/flags.go
- [ ] T049 [P] [US2] Implement JSON output formatter in wire/actor/cmd/format.go
- [ ] T050 [P] [US2] Implement human-readable output formatter in wire/actor/cmd/format.go
- [ ] T051 [US2] Write unit tests for formatters in wire/actor/cmd/format_test.go
- [ ] T052 [P] [US2] Implement wire-actor create command in wire/actor/cmd/create.go
- [ ] T053 [P] [US2] Implement wire-actor start command in wire/actor/cmd/start.go
- [ ] T054 [P] [US2] Implement wire-actor stop command in wire/actor/cmd/stop.go
- [ ] T055 [P] [US2] Implement wire-actor status command in wire/actor/cmd/status.go
- [ ] T056 [P] [US2] Implement wire-actor list command in wire/actor/cmd/list.go
- [ ] T057 [P] [US2] Implement wire-actor history command in wire/actor/cmd/history.go
- [ ] T058 [US2] Implement main.go CLI dispatcher in wire/actor/cmd/main.go
- [ ] T059 [P] [US2] Implement stdin message reading for wire-message send in wire/message/cmd/send.go
- [ ] T060 [P] [US2] Implement wire-message send command with JSON and text input in wire/message/cmd/send.go
- [ ] T061 [P] [US2] Implement wire-message receive command in wire/message/cmd/receive.go
- [ ] T062 [P] [US2] Implement wire-message query command in wire/message/cmd/query.go
- [ ] T063 [P] [US2] Implement wire-message trace command in wire/message/cmd/trace.go
- [ ] T064 [P] [US2] Implement wire-message flows command in wire/message/cmd/flows.go
- [ ] T065 [US2] Implement main.go CLI dispatcher in wire/message/cmd/main.go
- [ ] T066 [US2] Implement error output to stderr with exit codes in wire/actor/cmd/errors.go and wire/message/cmd/errors.go
- [ ] T067 [US2] Verify all US2 tests pass and acceptance criteria met

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

---

## Phase 5: User Story 6 - Test-First Development Support (Priority: P1)

**Goal**: Provide comprehensive test utilities for TDD workflow with mock actors and assertions

**Independent Test**: Write test with mock actors, send messages, verify behavior before implementing actual code

**NOTE**: This story was promoted to P1 implementation early because it's needed for remaining user stories

### Tests for User Story 6 (TDD - REQUIRED)

- [ ] T068 [P] [US6] Test that testutil.NewTestSystem() creates isolated environments in wire/testutil/isolation_test.go
- [ ] T069 [P] [US6] Test that mock actors behave identically to real actors in wire/testutil/mock_test.go
- [ ] T070 [P] [US6] Test assertion helper functions in wire/testutil/assert_test.go

### Implementation for User Story 6

- [ ] T071 [P] [US6] Enhance testutil.NewTestSystem() with cleanup tracking in wire/testutil/mock.go
- [ ] T072 [P] [US6] Implement testutil.CreateActor() for mock actors in wire/testutil/mock.go
- [ ] T073 [P] [US6] Implement testutil.Send() helper in wire/testutil/mock.go
- [ ] T074 [P] [US6] Implement testutil.LastMessageFor() in wire/testutil/mock.go
- [ ] T075 [P] [US6] Implement testutil.AllMessagesFor() in wire/testutil/mock.go
- [ ] T076 [P] [US6] Enhance AssertMessageReceived with timeout in wire/testutil/assert.go
- [ ] T077 [P] [US6] Implement AssertEqual for message content in wire/testutil/assert.go
- [ ] T078 [P] [US6] Implement AssertNoMessages helper in wire/testutil/assert.go
- [ ] T079 [US6] Implement test failure reporting with actor/message context in wire/testutil/assert.go
- [ ] T080 [US6] Verify all US6 tests pass and acceptance criteria met

**Checkpoint**: Test utilities now ready for remaining user stories

---

## Phase 6: User Story 3 - Dynamic Protocol Negotiation (Priority: P2)

**Goal**: Enable actors with different protocol versions to automatically negotiate compatible versions

**Independent Test**: Create actors with different protocol versions, verify framework negotiateth compatible version

### Tests for User Story 3 (TDD - REQUIRED)

- [ ] T081 [P] [US3] Contract test for protocol version compatibility check in wire/protocol/compat_test.go
- [ ] T082 [P] [US3] Integration test for automatic protocol negotiation in wire/integration/protocol_negotiation_test.go
- [ ] T083 [P] [US3] Integration test for incompatible protocol detection in wire/integration/protocol_incompatible_test.go
- [ ] T084 [P] [US3] Integration test for protocol negotiation before message exchange in wire/integration/protocol_before_messages_test.go

### Implementation for User Story 3

- [ ] T085 [P] [US3] Implement protocol version comparison in wire/version/compat.go
- [ ] T086 [P] [US3] Implement MAJOR version matching rules in wire/version/compat.go
- [ ] T087 [US3] Write unit tests for version compatibility in wire/version/compat_test.go
- [ ] T088 [P] [US3] Implement ProtocolNegotiation type in wire/protocol/negotiation.go
- [ ] T089 [P] [US3] Implement Negotiate() method with version selection in wire/protocol/negotiation.go
- [ ] T090 [P] [US3] Implement negotiation cache for actor pairs in wire/protocol/negotiation.go
- [ ] T091 [US3] Write unit tests for protocol negotiation in wire/protocol/negotiation_test.go
- [ ] T092 [US3] Integrate protocol negotiation into Router.Route() in wire/message/router.go
- [ ] T093 [US3] Implement incompatibility error reporting in wire/protocol/negotiation.go
- [ ] T094 [P] [US3] Implement wire-protocol negotiate CLI command in wire/protocol/cmd/negotiate.go
- [ ] T095 [P] [US3] Implement wire-protocol compat CLI command in wire/protocol/cmd/compat.go
- [ ] T096 [P] [US3] Implement wire-protocol cache CLI command in wire/protocol/cmd/cache.go
- [ ] T097 [P] [US3] Implement wire-protocol register CLI command in wire/protocol/cmd/register.go
- [ ] T098 [US3] Implement main.go CLI dispatcher in wire/protocol/cmd/main.go
- [ ] T099 [US3] Verify all US3 tests pass and acceptance criteria met

**Checkpoint**: Protocol negotiation functional independently

---

## Phase 7: User Story 4 - Behavior Composition (Priority: P2)

**Goal**: Enable composition of multiple behaviors (logging, validation, transformation) into actors

**Independent Test**: Create actor with composed behaviors, send message, verify behaviors executeth in order

### Tests for User Story 4 (TDD - REQUIRED)

- [ ] T100 [P] [US4] Integration test for behavior composition order in wire/integration/behavior_composition_test.go
- [ ] T101 [P] [US4] Integration test for behavior message modification in wire/integration/behavior_transform_test.go
- [ ] T102 [P] [US4] Integration test for behavior rejection (validation) in wire/integration/behavior_validation_test.go
- [ ] T103 [P] [US4] Integration test for behavior failure handling in wire/integration/behavior_error_test.go

### Implementation for User Story 4

- [ ] T104 [P] [US4] Implement Behavior interface in wire/behavior/behavior.go (Name, Process, Config)
- [ ] T105 [P] [US4] Implement NextFunc type and behavior chaining in wire/behavior/behavior.go
- [ ] T106 [US4] Write unit tests for Behavior interface in wire/behavior/behavior_test.go
- [ ] T107 [P] [US4] Implement LoggingBehavior in wire/behavior/builtin/logging.go
- [ ] T108 [P] [US4] Implement ValidationBehavior in wire/behavior/builtin/validation.go
- [ ] T109 [P] [US4] Implement TransformBehavior in wire/behavior/builtin/transform.go
- [ ] T110 [P] [US4] Implement FilterBehavior in wire/behavior/builtin/filter.go
- [ ] T111 [P] [US4] Implement RateLimitBehavior in wire/behavior/builtin/ratelimit.go
- [ ] T112 [US4] Write unit tests for built-in behaviors in wire/behavior/builtin/builtin_test.go
- [ ] T113 [US4] Implement behavior chain execution in Actor message processing in wire/actor/lifecycle.go
- [ ] T114 [US4] Implement behavior error handling and chain short-circuit in wire/actor/lifecycle.go
- [ ] T115 [US4] Verify all US4 tests pass and acceptance criteria met

**Checkpoint**: Behavior composition functional independently

---

## Phase 8: User Story 5 - Observable Message Flows (Priority: P2)

**Goal**: Enable attachment of observers to actors for debugging and monitoring without affecting delivery

**Independent Test**: Attach observer to actors, send messages, verify observer receiveth all events without delays

### Tests for User Story 5 (TDD - REQUIRED)

- [ ] T116 [P] [US5] Integration test for observer receiving all events in wire/integration/observer_events_test.go
- [ ] T117 [P] [US5] Integration test for multiple observers in wire/integration/observer_multiple_test.go
- [ ] T118 [P] [US5] Integration test for structured JSON logging in wire/integration/observer_logging_test.go
- [ ] T119 [P] [US5] Integration test for observer not delaying delivery in wire/integration/observer_performance_test.go

### Implementation for User Story 5

- [ ] T120 [P] [US5] Implement Observer interface methods in wire/observer/observer.go (OnMessageSent, OnMessageReceived, OnMessageProcessed, OnError)
- [ ] T121 [P] [US5] Implement observer Filter function in wire/observer/observer.go
- [ ] T122 [US5] Write unit tests for Observer interface in wire/observer/observer_test.go
- [ ] T123 [P] [US5] Implement LoggerObserver with structured logging in wire/observer/logger.go
- [ ] T124 [P] [US5] Implement StructuredLogger JSON output in wire/observer/logger.go
- [ ] T125 [P] [US5] Implement correlation ID tracking in wire/observer/logger.go
- [ ] T126 [US5] Write unit tests for LoggerObserver in wire/observer/logger_test.go
- [ ] T127 [US5] Implement asynchronous observer notification in Actor in wire/actor/lifecycle.go
- [ ] T128 [US5] Implement Actor.AttachObserver() and DetachObserver() in wire/actor/actor.go
- [ ] T129 [P] [US5] Implement wire-observer attach CLI command in wire/observer/cmd/attach.go
- [ ] T130 [P] [US5] Implement wire-observer detach CLI command in wire/observer/cmd/detach.go
- [ ] T131 [P] [US5] Implement wire-observer watch CLI command in wire/observer/cmd/watch.go
- [ ] T132 [P] [US5] Implement wire-observer logs CLI command in wire/observer/cmd/logs.go
- [ ] T133 [P] [US5] Implement wire-observer stats CLI command in wire/observer/cmd/stats.go
- [ ] T134 [US5] Implement main.go CLI dispatcher in wire/observer/cmd/main.go
- [ ] T135 [US5] Verify all US5 tests pass and acceptance criteria met

**Checkpoint**: Observability functional independently

---

## Phase 9: User Story 7 - Versioned Component Evolution (Priority: P3)

**Goal**: Enable version-based compatibility checking for actor communication

**Independent Test**: Deploy actors with different versions, verify compatibility checks and version-based routing

### Tests for User Story 7 (TDD - REQUIRED)

- [ ] T136 [P] [US7] Integration test for compatible version communication in wire/integration/version_compat_test.go
- [ ] T137 [P] [US7] Integration test for incompatible MAJOR version detection in wire/integration/version_incompatible_test.go
- [ ] T138 [P] [US7] Integration test for concurrent multi-version actors in wire/integration/version_concurrent_test.go
- [ ] T139 [P] [US7] Integration test for version metadata in diagnostics in wire/integration/version_metadata_test.go

### Implementation for User Story 7

- [ ] T140 [P] [US7] Implement version compatibility enforcement in Router in wire/message/router.go
- [ ] T141 [P] [US7] Implement MAJOR version mismatch prevention in wire/version/compat.go
- [ ] T142 [US7] Write unit tests for version enforcement in wire/version/compat_test.go
- [ ] T143 [US7] Integrate version checking into message routing in wire/message/router.go
- [ ] T144 [US7] Implement version metadata in CLI status output in wire/actor/cmd/status.go
- [ ] T145 [P] [US7] Implement wire-version check CLI command in wire/version/cmd/check.go
- [ ] T146 [P] [US7] Implement wire-version compare CLI command in wire/version/cmd/compare.go
- [ ] T147 [US7] Implement main.go CLI dispatcher in wire/version/cmd/main.go
- [ ] T148 [US7] Verify all US7 tests pass and acceptance criteria met

**Checkpoint**: All user stories now independently functional

---

## Phase 10: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [ ] T149 [P] Implement optional file-based persistence in wire/message/persistence.go
- [ ] T150 [P] Implement message log format (append-only JSON) in wire/message/persistence.go
- [ ] T151 [P] Implement actor state snapshot format in wire/actor/persistence.go
- [ ] T152 [P] Write unit tests for persistence in wire/message/persistence_test.go and wire/actor/persistence_test.go
- [ ] T153 [P] Implement configuration file support (~/.wire/actor-config.json) in wire/actor/config.go
- [ ] T154 [P] Implement environment variable support in all CLI commands
- [ ] T155 [P] Add examples/simple_actors/ example application
- [ ] T156 [P] Add examples/chat_system/ example application
- [ ] T157 [P] Implement backpressure detection and reporting in wire/message/router.go
- [ ] T158 [P] Implement circular dependency detection in wire/message/router.go
- [ ] T159 [P] Write additional unit tests to achieve >80% coverage
- [ ] T160 [P] Run go test ./... -cover to verify coverage targets
- [ ] T161 [P] Implement quickstart.md scenario validation tests in wire/integration/quickstart_test.go
- [ ] T162 Run all integration tests to verify end-to-end functionality
- [ ] T163 [P] Add godoc comments to all exported types and functions
- [ ] T164 [P] Run golangci-lint run for code quality checks
- [ ] T165 [P] Run go fmt ./... for code formatting
- [ ] T166 Build all CLI binaries with go build ./...
- [ ] T167 Manual testing of CLI commands per quickstart.md scenarios
- [ ] T168 Performance testing for <100ms latency and 1000+ concurrent actors
- [ ] T169 Update Makefile with all build, test, lint targets
- [ ] T170 Create README.md with installation and usage instructions

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Story 1 (Phase 3)**: Depends on Foundational - MVP target
- **User Story 2 (Phase 4)**: Depends on Foundational and User Story 1 (needs actors and messaging)
- **User Story 6 (Phase 5)**: Depends on Foundational - enables better testing for remaining stories
- **User Story 3 (Phase 6)**: Depends on Foundational - independent of other user stories
- **User Story 4 (Phase 7)**: Depends on Foundational - independent of other user stories
- **User Story 5 (Phase 8)**: Depends on Foundational - independent of other user stories
- **User Story 7 (Phase 9)**: Depends on Foundational and User Story 3 (needs protocol negotiation)
- **Polish (Phase 10)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories ✅ INDEPENDENT
- **User Story 2 (P1)**: Depends on User Story 1 (needs working actors and messaging for CLI)
- **User Story 3 (P2)**: Can start after Foundational (Phase 2) - No dependencies on other stories ✅ INDEPENDENT
- **User Story 4 (P2)**: Can start after Foundational (Phase 2) - No dependencies on other stories ✅ INDEPENDENT
- **User Story 5 (P2)**: Can start after Foundational (Phase 2) - No dependencies on other stories ✅ INDEPENDENT
- **User Story 6 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories ✅ INDEPENDENT
- **User Story 7 (P3)**: Depends on User Story 3 (protocol negotiation) - integrates version compatibility

### Within Each User Story

- Tests (TDD) MUST be written and FAIL before implementation
- Core types before services
- Services before CLI commands
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

**Phase 1 (Setup)**: All tasks T002-T006 can run in parallel

**Phase 2 (Foundational)**:
- T009, T012, T015, T018, T020, T024 can run in parallel (different test files)
- T008, T011, T014, T017, T019, T022, T023 can run in parallel after their respective types exist

**Phase 3 (User Story 1)**:
- Tests T025-T028 can all run in parallel
- Implementation: T029-T030, T032-T033, T035-T036, T038-T039 can run in parallel (different files)

**Phase 4 (User Story 2)**:
- Tests T043-T047 can all run in parallel
- CLI commands T052-T057, T059-T064 can run in parallel (different command files)
- Formatters T048-T050 can run in parallel

**Phase 5 (User Story 6)**:
- Tests T068-T070 can all run in parallel
- Implementations T071-T078 can run in parallel (different functionality areas)

**Phase 6 (User Story 3)**:
- Tests T081-T084 can all run in parallel
- CLI commands T094-T097 can run in parallel
- Core impl T085-T086, T088-T090 can be parallelized by different developers

**Phase 7 (User Story 4)**:
- Tests T100-T103 can all run in parallel
- Built-in behaviors T107-T111 can all run in parallel (different behavior files)

**Phase 8 (User Story 5)**:
- Tests T116-T119 can all run in parallel
- CLI commands T129-T133 can all run in parallel
- T120-T121, T123-T125 can run in parallel (interface vs implementation)

**Phase 9 (User Story 7)**:
- Tests T136-T139 can all run in parallel
- T145-T146 can run in parallel (different CLI commands)

**Phase 10 (Polish)**:
- T149-T152, T153-T154, T155-T156, T157-T158, T159-T170 mostly parallelizable

**Cross-User-Story Parallelization**:
After Foundational phase (T007-T024), the following user stories can be worked on in parallel by different team members:
- User Story 1 (T025-T042)
- User Story 3 (T081-T099)
- User Story 4 (T100-T115)
- User Story 5 (T116-T135)
- User Story 6 (T068-T080)

User Story 2 and User Story 7 must wait for their dependencies but could still be started in parallel with later independent stories.

---

## Parallel Example: Foundational Phase

```bash
# Launch all test files in parallel (after types are implemented):
Task: "Write unit tests for Version in wire/version/version_test.go"
Task: "Write unit tests for Message in wire/message/message_test.go"
Task: "Write unit tests for Actor state in wire/actor/actor_test.go"
Task: "Write unit tests for ActorSystem in wire/actor/system_test.go"
Task: "Write unit tests for Protocol in wire/protocol/protocol_test.go"
Task: "Write unit tests for testutil in wire/testutil/testutil_test.go"
```

---

## Parallel Example: User Story 1

```bash
# Launch all tests for User Story 1 together (TDD):
Task: "Contract test for actor creation in wire/integration/actor_creation_test.go"
Task: "Integration test for two-actor message exchange in wire/integration/basic_messaging_test.go"
Task: "Integration test for message history chronological order in wire/integration/message_history_test.go"
Task: "Integration test for message flow observation in wire/integration/message_flows_test.go"

# After tests fail, launch implementations in parallel:
Task: "Implement Actor.Start() goroutine with mailbox processing in wire/actor/lifecycle.go"
Task: "Implement Actor.Stop() with graceful shutdown in wire/actor/lifecycle.go"
Task: "Implement Router type and Route() method in wire/message/router.go"
Task: "Implement message delivery with backpressure handling in wire/message/router.go"
Task: "Implement message history storage (in-memory) in wire/message/history.go"
Task: "Implement GetHistory() with chronological ordering in wire/message/history.go"
Task: "Implement MessageEvent types in wire/observer/events.go"
Task: "Implement basic Observer interface in wire/observer/observer.go"
```

---

## Parallel Example: User Story 4 (Behavior Composition)

```bash
# Launch all built-in behaviors in parallel:
Task: "Implement LoggingBehavior in wire/behavior/builtin/logging.go"
Task: "Implement ValidationBehavior in wire/behavior/builtin/validation.go"
Task: "Implement TransformBehavior in wire/behavior/builtin/transform.go"
Task: "Implement FilterBehavior in wire/behavior/builtin/filter.go"
Task: "Implement RateLimitBehavior in wire/behavior/builtin/ratelimit.go"
```

---

## Implementation Strategy

### MVP First (User Stories 1 + 2 + 6 Only - All P1)

1. Complete Phase 1: Setup (T001-T006)
2. Complete Phase 2: Foundational (T007-T024) - CRITICAL
3. Complete Phase 3: User Story 1 (T025-T042)
4. Complete Phase 4: User Story 2 (T043-T067)
5. Complete Phase 5: User Story 6 (T068-T080)
6. **STOP and VALIDATE**: Test all P1 stories independently
7. Run quickstart scenarios 1, 2, and 6
8. Deploy/demo if ready

**MVP delivers**: Basic actor system with CLI controls and strong test support - fully usable framework

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready (T001-T024)
2. Add User Story 1 → Test independently → Basic actors work (T025-T042)
3. Add User Story 2 → Test independently → CLI controls work (T043-T067)
4. Add User Story 6 → Test independently → MVP complete! (T068-T080)
5. Add User Story 3 → Test independently → Protocol negotiation (T081-T099)
6. Add User Story 4 → Test independently → Behavior composition (T100-T115)
7. Add User Story 5 → Test independently → Full observability (T116-T135)
8. Add User Story 7 → Test independently → Version management (T136-T148)
9. Polish → Production ready (T149-T170)

Each story adds value without breaking previous stories.

### Parallel Team Strategy

With multiple developers after Foundational phase completes:

**Setup + Foundational**: Entire team works together on T001-T024 (blocking for all)

**After Foundational Phase Complete**:
- **Developer A**: User Story 1 - Basic messaging (T025-T042)
- **Developer B**: User Story 6 - Test utilities (T068-T080)
- **Developer C**: User Story 3 - Protocol negotiation (T081-T099)
- **Developer D**: User Story 4 - Behavior composition (T100-T115)
- **Developer E**: User Story 5 - Observability (T116-T135)

**After User Story 1 Complete**:
- **Developer A**: User Story 2 - CLI (T043-T067) [depends on US1]

**After User Story 3 Complete**:
- **Developer C**: User Story 7 - Versioning (T136-T148) [depends on US3]

**Final Phase**:
- **All developers**: Polish & testing (T149-T170)

---

## Task Counts

**Total Tasks**: 170

**By Phase**:
- Phase 1 (Setup): 6 tasks
- Phase 2 (Foundational): 18 tasks
- Phase 3 (User Story 1 - P1): 18 tasks
- Phase 4 (User Story 2 - P1): 25 tasks
- Phase 5 (User Story 6 - P1): 13 tasks
- Phase 6 (User Story 3 - P2): 19 tasks
- Phase 7 (User Story 4 - P2): 16 tasks
- Phase 8 (User Story 5 - P2): 20 tasks
- Phase 9 (User Story 7 - P3): 13 tasks
- Phase 10 (Polish): 22 tasks

**By Priority** (User Stories only):
- P1 Stories: 76 tasks (US1: 18, US2: 25, US6: 13, plus 20 foundational that block them)
- P2 Stories: 55 tasks (US3: 19, US4: 16, US5: 20)
- P3 Stories: 13 tasks (US7: 13)
- Setup + Polish: 28 tasks

**MVP Scope** (P1 only): 82 tasks (Setup: 6 + Foundational: 18 + US1: 18 + US2: 25 + US6: 13 + Initial Polish: 2)

**Parallelizable Tasks**: 98 tasks marked with [P] (58% of all tasks)

**Test Tasks**: 39 contract/integration test tasks (23% of all tasks) - TDD enforced

---

## Notes

- [P] tasks = different files, no dependencies, can run in parallel
- [Story] label maps task to specific user story for traceability
- Each user story is independently completable and testable
- TDD is REQUIRED per spec.md - all tests must FAIL before implementation
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Run `go test ./...` frequently to ensure tests pass
- Run `golangci-lint run` before committing
- Use `make test`, `make build`, `make lint` from Makefile
- Verify quickstart.md scenarios work for each completed user story
- Performance targets: <100ms latency, 1000+ actors, <1s protocol negotiation
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence

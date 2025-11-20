# Wire Framework - Shared Task Notes

## Current Status

### Completed (This Iteration)
- ✅ Phase 1: Setup complete (T001-T006)
  - Go module initialized at `wire/`
  - All package directories created
  - Makefile with build/test/lint targets
  - .gitignore configured

- ✅ Phase 2: Foundational - Mostly Complete (T007-T020)
  - Version package fully implemented with tests (T007-T009) ✅
  - Message package fully implemented with tests (T010-T012) ✅
  - Actor and ActorSystem fully implemented with tests (T013-T018) ✅
  - Protocol package fully implemented with tests (T019-T020) ✅

### In Progress
- Phase 2: Foundational infrastructure (T021-T024)
  - Next: Implement testutil package (mock actors, assertions, fixtures)

### What's Working
- `go test ./... -v` - All tests pass (version, message, actor, protocol)
- Version semantic versioning with MAJOR.MINOR.BUILD format
- Message validation with UTF-8 checking and size limits
- Message routing metadata (correlation IDs, headers, reply-to)
- Actor lifecycle management (Created, Active, Paused, Shutdown states)
- ActorSystem with registry, CreateActor(), GetActor(), RemoveActor(), Shutdown()
- Protocol versioning and compatibility checking
- Default Wire protocols (1.0.0 and 1.1.0)

## Next Steps (Priority Order)

1. **Implement testutil package** (T021-T024) ⚡ CURRENT
   - NewTestSystem() with cleanup tracking
   - Mock actors and test fixtures
   - Assertion helpers (AssertMessageReceived, AssertEqual, AssertNoMessages)
   - Test utilities for TDD workflow

2. **Begin User Story 1** (Phase 3, T025-T042)
   - Write integration tests FIRST (TDD)
   - Implement actor lifecycle (Start, Stop goroutines)
   - Implement message Router and delivery
   - Implement message history storage
   - Implement basic Observer events

3. **User Story 2: CLI Interface** (Phase 4, T043-T067)
   - CLI flag parsing and output formatting
   - wire-actor commands (create, start, stop, status, list, history)
   - wire-message commands (send, receive, query, trace, flows)

4. **User Story 6: Enhanced Test Support** (Phase 5, T068-T080)
   - Enhanced test isolation
   - Additional assertion helpers
   - Better test failure reporting

## Important Context

### Architecture Decisions
- Library-first: Each package is standalone with CLI interface
- Test-first: All tests written before implementation (TDD enforced)
- Message passing: Text-based, UTF-8 validated, max 1MB
- Versioning: MAJOR must match for compatibility
- Actor system: Context-based cancellation, goroutine-per-actor model
- Thread safety: RWMutex for actor state, system registry

### Testing Strategy
- Unit tests for each package (message_test.go, version_test.go, etc.)
- Integration tests in `integration/` directory
- Contract tests for CLI interfaces
- Use table-driven tests consistently
- Test coverage target: >80%

### Build Commands
```bash
cd wire/
make test         # Run all tests
make build        # Build all packages
make lint         # Run golangci-lint
make format       # Format code
go test ./... -v  # Verbose test output
go test ./... -cover  # Test with coverage
```

### Test Results (Latest)
```
✅ version package: 8/8 tests pass
✅ message package: 8/8 tests pass
✅ actor package: 10/10 tests pass
✅ protocol package: 11/11 tests pass
Total: 37/37 tests passing
```

## Blockers / Issues
None currently. Foundation is solid and ready for next phase.

## Notes for Next Developer

### Immediate Tasks
1. Continue with testutil package implementation
2. Create testutil/mock.go with NewTestSystem() and cleanup tracking
3. Create testutil/assert.go with assertion helpers
4. Create testutil/fixtures.go with mock actors and test messages
5. Write comprehensive tests for testutil package

### After Testutil Complete
- Begin User Story 1 implementation
- MUST write integration tests FIRST (TDD enforced)
- Follow test -> fail -> implement -> pass cycle
- Keep commits small and focused

### Code Style Reminders
- Use Middle English style per CLAUDE.md ("doth", "hath", "betwixt", etc.)
- Comment all exported types and functions with godoc style
- Keep functions small and focused
- Use table-driven tests
- Error messages should be descriptive

### Architecture Notes
- Actors communicate through channels (Mailbox)
- ActorSystem manages actor lifecycle and registry
- Context used for cancellation throughout
- Thread-safe operations use RWMutex pattern
- Protocols are immutable after creation (Clone for modifications)

## Progress Metrics
- Phase 1 (Setup): 6/6 tasks complete (100%)
- Phase 2 (Foundational): 14/18 tasks complete (78%)
- Overall: 20/170 tasks complete (12%)
- MVP Progress (P1 stories): 20/82 tasks complete (24%)

## Performance Notes
- Message size limited to 1MB
- Actor mailbox default size: 100 messages
- System can track unlimited actors (unless MaxActors set)
- All operations designed for <100ms latency target

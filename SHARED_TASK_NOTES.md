# Wire Framework - Development Notes

## Current Status

**Completed:** Phases 1-3 (T001-T041 partially complete)
- ✅ Phase 1: Setup complete (T001-T006)
- ✅ Phase 2: Foundational infrastructure complete (T007-T024)
- ✅ Phase 3: User Story 1 core implementation (T029-T040)
  - Actor lifecycle, Router, History, Observer basics done
  - Integration tests T025-T026 passing
  - Tests T027-T028 skipped (awaiting full integration)

**Next Tasks:** Complete Phase 3, then Phase 4 (CLI)

## What's Working

All tests pass (56 tests):
- Version semantic versioning with compatibility checking
- Message creation, validation, UTF-8 enforcement, size limits
- Actor state machine (Created → Active → Paused → Shutdown)
- ActorSystem registry and lifecycle management
- Protocol compatibility checking
- Actor lifecycle (Start, Stop, Pause, Resume) with goroutines
- Message Router with backpressure handling
- Message History with chronological ordering
- Observer events (MessageSent, MessageReceived, MessageProcessed)
- Test utilities and assertions

## Next Steps

1. **Complete Phase 3 (T041-T042):**
   - Integrate observer notification into Actor message processing
   - Update message history integration tests
   - Verify all US1 acceptance criteria met

2. **Phase 4 - CLI (T043-T067):**
   - Implement CLI flag parsing and output formatters
   - Create wire-actor commands (create, start, stop, status, list, history)
   - Create wire-message commands (send, receive, query, trace, flows)
   - Add error handling with proper exit codes

3. **Phase 5 - Test utilities enhancement (T068-T080):**
   - Enhance testutil for better TDD workflow
   - Add mock actors and advanced assertions

## Key Architecture Notes

- **Library-first**: Each package is standalone with its own CLI in cmd/ subdirectory
- **TDD Required**: Write tests FIRST, ensure they FAIL, then implement
- **Middle English style**: Code comments use "createth", "sendeth", etc. per CLAUDE.md
- **Concurrency**: Actor.Start() runs message processing in goroutine
- **Backpressure**: Router has 5s timeout (configurable) for full mailboxes
- **Observer pattern**: Events are basic now, will be enhanced in Phase 8 (US5)

## Important Files

- `/wire/` - Main Go module
- `/specs/001-wire-framework/tasks.md` - Full task list (170 tasks)
- `/specs/001-wire-framework/spec.md` - Feature specification with user stories

## Testing

```bash
cd wire/
go test ./... -v        # Run all tests
go test ./... -cover    # With coverage
make test              # Via Makefile
```

## Notes for Next Developer

- Don't skip writing tests first (TDD is non-negotiable per spec)
- Actor lifecycle needs observer integration (T041) before US1 is complete
- Router implements ActorRegistry interface but needs ActorSystem adapter
- Message history is working but not yet integrated with Actor processing
- CLI will need persistent state (file-based or in-memory registry)
- Follow Middle English style in comments ("createth", "sendeth", etc.)

## Progress Metrics

- **Total tasks:** 170
- **Completed:** ~41 tasks (Phases 1-2 complete, Phase 3 ~80% done)
- **Remaining:** ~129 tasks
- **Test coverage:** Good (all core packages have tests)
- **MVP progress:** ~40% (Phase 1-3 of 5 MVP phases)

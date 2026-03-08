---
phase: 03-question-strategy-and-finalization
plan: 02
subsystem: engine
tags: [finalize, strategy, predefined-questions, force-finalize, covered-questions]

# Dependency graph
requires:
  - phase: 03-question-strategy-and-finalization
    provides: "PredefinedQuestion types, QuestionMode/GenerationStrategy enums, prompt building with predefined sections, finalization prompt, Session fields"
provides:
  - "Engine.Finalize method for premature session finalization"
  - "Strategy-aware Engine.Start storing PredefinedQuestions and Strategy on session"
  - "Strategy-aware Engine.Submit with Goal reconstruction, CoveredQuestions tracking, and force-finalize"
  - "Force-finalize logic for predefined-only mode exhaustion"
affects: [04-demo-server-and-hardening]

# Tech tracking
tech-stack:
  added: []
  patterns: [forceFinalize internal helper for reusable finalization LLM call, idempotent Finalize on done sessions]

key-files:
  created: []
  modified: [engine.go, engine_test.go]

key-decisions:
  - "forceFinalize as private helper mutating session in-place, caller saves"
  - "CoveredQuestions tracked cumulatively via simple length comparison for exhaustion detection"
  - "Finalize stores Result on session for idempotent re-retrieval"

patterns-established:
  - "SystemPrompt override pattern: Engine sets SystemPrompt on GenerateRequest for both strategy-aware and finalization prompts"
  - "Force-finalize pattern: predefined-only exhaustion triggers separate LLM call with finalization prompt"

requirements-completed: [QSTR-01, QSTR-02, CORE-06]

# Metrics
duration: 3min
completed: 2026-03-08
---

# Phase 3 Plan 02: Engine Finalize, Strategy-Aware Start/Submit, and Force-Finalize Summary

**Engine.Finalize for premature finalization with idempotency, strategy-aware Submit with CoveredQuestions tracking and force-finalize for predefined-only exhaustion**

## Performance

- **Duration:** 3 min
- **Started:** 2026-03-08T21:55:42Z
- **Completed:** 2026-03-08T21:58:35Z
- **Tasks:** 1 (TDD: RED + GREEN)
- **Files modified:** 2

## Accomplishments
- Engine.Finalize returns partial results on active sessions, idempotent on done sessions
- Engine.Start stores PredefinedQuestions and Strategy on session for later reconstruction
- Engine.Submit reconstructs full Goal with PredefinedQuestions/Strategy, sets SystemPrompt, tracks CoveredQuestions
- Force-finalize in predefined-only mode triggers on exhaustion (all covered or no questions returned)
- Hybrid mode correctly avoids force-finalize when predefined questions are covered
- All 27 engine tests pass (15 existing + 12 new) with race detection

## Task Commits

Each task was committed atomically:

1. **Task 1: Engine.Finalize and strategy-aware Start/Submit with force-finalize**
   - `b000a42` (test: add failing tests for Finalize, strategy-aware Start/Submit, force-finalize)
   - `c809286` (feat: implement Engine.Finalize, strategy-aware Start/Submit, force-finalize)

## Files Created/Modified
- `engine.go` - Added Finalize method, forceFinalize helper, strategy-aware Start (stores PredefinedQuestions/Strategy), strategy-aware Submit (Goal reconstruction, SystemPrompt, CoveredQuestions tracking, force-finalize logic)
- `engine_test.go` - 12 new tests covering Finalize (active, idempotent, non-existent, messages, prompt), Start (stores predefined, no regression), Submit (reconstructs goal, covered questions, force-finalize all-covered, force-finalize no-questions, hybrid no-force)

## Decisions Made
- forceFinalize as private helper that mutates session in-place; caller is responsible for saving to store
- CoveredQuestions exhaustion uses simple `len(covered) >= len(predefined)` check since indices are cumulative
- Finalize stores Result on session struct so idempotent calls can return it without LLM call
- SystemPrompt set on all Submit/Finalize GenerateRequest calls for consistent prompt behavior

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- All Phase 3 requirements complete (QSTR-01, QSTR-02, CORE-06)
- Engine has full orchestration: Start, Submit, Finalize with strategy awareness
- Ready for Phase 4: demo server and security hardening

---
*Phase: 03-question-strategy-and-finalization*
*Completed: 2026-03-08*

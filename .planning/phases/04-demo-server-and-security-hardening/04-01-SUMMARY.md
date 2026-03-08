---
phase: 04-demo-server-and-security-hardening
plan: 01
subsystem: security
tags: [prompt-injection, output-validation, regex, security-hardening]

# Dependency graph
requires:
  - phase: 03-question-strategy-and-finalization
    provides: Engine.Submit, Engine.Finalize, forceFinalize methods
provides:
  - ScanInput function for prompt injection detection
  - ValidateOutput function for output leakage detection
  - WithInputScanning and WithOutputValidation engine options
  - Automatic input scanning and output validation in Submit/Finalize/forceFinalize
affects: [demo-server, api-layer]

# Tech tracking
tech-stack:
  added: []
  patterns: [regex-based input scanning, output leakage validation with retry]

key-files:
  created: [security.go, security_test.go]
  modified: [engine.go, options.go, engine_test.go]

key-decisions:
  - "Phrase-level regex patterns to minimize false positives on natural language"
  - "Output validation retries provider once before returning error"
  - "Both features enabled by default, disableable via engine options"

patterns-established:
  - "Security scanning as pre-provider gate in Submit"
  - "Output validation with single retry pattern across Submit/Finalize/forceFinalize"

requirements-completed: [SEC-02, SEC-03]

# Metrics
duration: 4min
completed: 2026-03-09
---

# Phase 4 Plan 1: Security Hardening Summary

**Regex-based input injection scanning and output leakage validation integrated into Engine Submit/Finalize with retry-once pattern**

## Performance

- **Duration:** 4 min
- **Started:** 2026-03-08T23:13:03Z
- **Completed:** 2026-03-08T23:17:00Z
- **Tasks:** 2
- **Files modified:** 5

## Accomplishments
- ScanInput detects role-switching, delimiter injection, and prompt extraction patterns while allowing natural language
- ValidateOutput catches system prompt markers, instruction disclosure, and schema leakage in question text and summary
- Engine defaults to scanning/validation ON, both disableable via WithInputScanning/WithOutputValidation options
- Submit blocks injection before provider call; Submit/Finalize/forceFinalize retry once on output leakage

## Task Commits

Each task was committed atomically:

1. **Task 1: Input scanner and output validator with tests** (TDD)
   - `dd6ae3d` (test: failing tests for input scanning and output validation)
   - `7f1ff76` (feat: implement ScanInput and ValidateOutput)
   - `da8c83f` (refactor: remove unused strings import)
2. **Task 2: Engine options and Submit/Finalize integration** (TDD)
   - `9a96113` (test: failing tests for engine security integration)
   - `183fc6f` (feat: integrate input scanning and output validation into engine)

## Files Created/Modified
- `security.go` - ScanInput and ValidateOutput functions with compiled regex pattern lists
- `security_test.go` - Unit tests for input scanning (12 tests) and output validation (6 tests)
- `engine.go` - inputScanningEnabled/outputValidationEnabled fields, scanning/validation integration
- `options.go` - WithInputScanning and WithOutputValidation engine options
- `engine_test.go` - 9 new engine tests for security integration

## Decisions Made
- Phrase-level regex patterns (e.g., "ignore previous instructions" not just "ignore") to minimize false positives on natural language
- Output validation retries provider call once before returning error, matching existing retry philosophy
- Both features enabled by default for automatic protection of all callers

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Security hardening complete, ready for demo server implementation
- All existing tests continue to pass with new security features

## Self-Check: PASSED

All 5 files found. All 5 commits verified.

---
*Phase: 04-demo-server-and-security-hardening*
*Completed: 2026-03-09*

# Roadmap: llmqa

## Overview

llmqa delivers a Go library that drives LLM-powered questionnaires from goal definitions to structured results. The roadmap moves from foundational types and a working LLM provider, through the core session-driven question loop with progress tracking and security, into advanced question strategies, and finally a demo server that exercises the complete API. Each phase delivers a testable, coherent capability.

## Phases

**Phase Numbering:**
- Integer phases (1, 2, 3): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

Decimal phases appear between their surrounding integers in numeric order.

- [ ] **Phase 1: Types, Interfaces, and LLM Provider** - Foundation types, provider interface, OpenRouter implementation with structured output and retry
- [x] **Phase 2: Session Management and Core Engine** - Session persistence, the question-answer turn loop, progress tracking, prompt construction with injection prevention (completed 2026-03-08)
- [x] **Phase 3: Question Strategy and Finalization** - Predefined question modes, configurable generation strategy, premature finalization (completed 2026-03-08)
- [ ] **Phase 4: Demo Server and Security Hardening** - Server-rendered HTMX demo UI, input pattern scanning, output validation hardening

## Phase Details

### Phase 1: Types, Interfaces, and LLM Provider
**Goal**: A working LLM provider that accepts structured prompts and returns validated, schema-conforming responses
**Depends on**: Nothing (first phase)
**Requirements**: CORE-01, LLM-01, LLM-02, LLM-03, LLM-04, SEC-01
**Success Criteria** (what must be TRUE):
  1. Caller can define questionnaire goals as Go structs with freeform text fields
  2. Library can send a prompt to OpenRouter and receive a JSON-schema-validated response containing questions
  3. Failed LLM API calls are retried with exponential backoff; permanent failures return a clear error
  4. Provider interface exists such that a new LLM backend can be implemented without changing core code
  5. System prompt is assembled with strict role separation isolating goals from user input
**Plans:** 2 plans

Plans:
- [ ] 01-01-PLAN.md — Foundation types, provider interface, and JSON schema generation
- [ ] 01-02-PLAN.md — OpenRouter provider with retry, prompt isolation, and functional options

### Phase 2: Session Management and Core Engine
**Goal**: A caller can run a complete multi-turn questionnaire session from first question to auto-finalization with progress tracking
**Depends on**: Phase 1
**Requirements**: CORE-02, CORE-03, CORE-04, CORE-05, SESS-01, SESS-02, SESS-03, PROG-01, QSTR-03
**Success Criteria** (what must be TRUE):
  1. Caller can call Submit(sessionID, answer) and receive next questions plus a progress percentage
  2. Session state persists across calls via Redis and survives process restarts
  3. Multiple concurrent sessions run independently without state corruption
  4. Progress percentage advances toward 100% as the LLM collects goal-relevant answers
  5. Session auto-finalizes at 100% progress, returning structured result data and an LLM-generated summary
**Plans:** 2/2 plans complete

Plans:
- [ ] 02-01-PLAN.md — Type evolution, session struct, and Redis persistence via go-cache
- [ ] 02-02-PLAN.md — Engine struct with Start/Submit API, progress tracking, and auto-finalization

### Phase 3: Question Strategy and Finalization
**Goal**: Callers can control how questions are generated -- predefined questions with behavioral modes, generation strategy selection, and premature finalization
**Depends on**: Phase 2
**Requirements**: QSTR-01, QSTR-02, CORE-06
**Success Criteria** (what must be TRUE):
  1. Caller can provide predefined questions that operate in guidance-only, contextual, or prioritized modes
  2. Caller can configure whether the LLM generates its own questions, uses only predefined ones, or a hybrid
  3. Caller can finalize a session before 100% completion and receive partial structured results
**Plans:** 2/2 plans complete

Plans:
- [x] 03-01-PLAN.md — Types, prompt building, and SystemPrompt override for predefined questions and finalization
- [x] 03-02-PLAN.md — Engine.Finalize, strategy-aware Start/Submit, and force-finalize logic

### Phase 4: Demo Server and Security Hardening
**Goal**: A developer can run a demo server to configure goals, test the questionnaire flow end-to-end, and the library defends against prompt injection attacks
**Depends on**: Phase 3
**Requirements**: DEMO-01, DEMO-02, DEMO-03, SEC-02, SEC-03
**Success Criteria** (what must be TRUE):
  1. Developer can start a demo server and access a web UI rendered with Go templates and HTMX
  2. Demo UI allows entering questionnaire goal text and starting a session
  3. Demo UI shows the full question-answer flow with progress and displays completion results
  4. User input is scanned for known prompt injection patterns before reaching the LLM
  5. LLM output is validated to ensure no prompt leakage or instruction disclosure
**Plans:** 1/2 plans executed

Plans:
- [ ] 04-01-PLAN.md — Input scanning, output validation, and engine security options (SEC-02, SEC-03)
- [ ] 04-02-PLAN.md — HTMX demo server with goal presets, chat UI, and end-to-end flow (DEMO-01, DEMO-02, DEMO-03)

## Progress

**Execution Order:**
Phases execute in numeric order: 1 -> 2 -> 3 -> 4

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Types, Interfaces, and LLM Provider | 2/2 | Complete | 2026-03-08 |
| 2. Session Management and Core Engine | 2/2 | Complete   | 2026-03-08 |
| 3. Question Strategy and Finalization | 2/2 | Complete | 2026-03-08 |
| 4. Demo Server and Security Hardening | 1/2 | In Progress|  |

# Requirements: llmqa

**Defined:** 2026-03-08
**Core Value:** Users can define questionnaire goals in plain text, and the library drives a structured conversation to fulfill those goals — safely, with progress tracking, and with clean structured output.

## v1 Requirements

Requirements for initial release. Each maps to roadmap phases.

### Core API

- [x] **CORE-01**: User can define questionnaire goals as freeform text
- [x] **CORE-02**: User can submit answers via single `Submit(sessionID, answer)` method that returns next questions and progress
- [x] **CORE-03**: Library returns freeform text questions to the caller
- [x] **CORE-04**: Library returns multiple choice questions with configurable max options
- [x] **CORE-05**: Library auto-finalizes when progress reaches 100%, returning structured result and LLM summary
- [x] **CORE-06**: Caller can finalize prematurely before 100% completion with partial results

### LLM Integration

- [x] **LLM-01**: Library defines a Provider interface for pluggable LLM backends
- [x] **LLM-02**: Library ships OpenRouter as first built-in provider via go-openrouter
- [x] **LLM-03**: LLM responses are enforced via JSON schema structured output
- [x] **LLM-04**: Library retries failed LLM API calls with exponential backoff and jitter

### Session & State

- [x] **SESS-01**: Session state persists in Redis via go-cache
- [x] **SESS-02**: Multiple concurrent sessions run independently keyed by session ID
- [x] **SESS-03**: Conversation history is managed across turns with state separation from application data

### Progress

- [x] **PROG-01**: Library reports overall progress percentage (0-100%) toward all questionnaire goals

### Security

- [x] **SEC-01**: System prompt is isolated from user input (strict role separation)
- [x] **SEC-02**: User input is scanned for known prompt injection patterns
- [x] **SEC-03**: LLM output is validated for prompt leakage or instruction disclosure

### Question Strategy

- [x] **QSTR-01**: Predefined questions support three modes: guidance-only, contextual, and prioritized
- [x] **QSTR-02**: Question generation strategy is configurable: generate-all, predefined-only, or hybrid
- [x] **QSTR-03**: Each turn returns one question type only (freeform OR multiple choice)

### Demo

- [ ] **DEMO-01**: Demo server with server-rendered web UI using Go templates and HTMX
- [ ] **DEMO-02**: Demo UI allows configuring questionnaire goal text
- [ ] **DEMO-03**: Demo UI allows testing questionnaire flow end-to-end

## v2 Requirements

Deferred to future release. Tracked but not in current roadmap.

### Providers

- **PROV-01**: Library ships Anthropic as built-in provider
- **PROV-02**: Library ships OpenAI-direct as built-in provider

### Session Storage

- **STOR-01**: Library defines a SessionStore interface for non-Redis backends
- **STOR-02**: Caller can provide custom session store implementation

### Conversation Management

- **CONV-01**: Long conversations are summarized to manage context window limits
- **CONV-02**: Conversation history is exportable for caller-side logging/auditing

### Observability

- **OBS-01**: Library emits OpenTelemetry spans for LLM calls and session operations
- **OBS-02**: Library exposes metrics for progress tracking accuracy

## Out of Scope

| Feature | Reason |
|---------|--------|
| Real-time LLM response streaming | Breaks structured output model; partial JSON is unparseable |
| Built-in user authentication | Caller's responsibility; creates coupling to auth systems |
| Database persistence beyond Redis | Caller can implement interface; library is not an ORM |
| Mixed question types per turn | Deliberate design constraint for simpler API and UX |
| Branching/conditional logic DSL | LLM handles dynamic flow naturally; DSL fights this |
| Multi-language / i18n support | Caller defines goals in target language; LLM responds accordingly |
| Image / file upload questions | Requires multimodal support; out of scope for text-based library |
| Mobile app | Library is backend-only; consumed by APIs |

## Traceability

Which phases cover which requirements. Updated during roadmap creation.

| Requirement | Phase | Status |
|-------------|-------|--------|
| CORE-01 | Phase 1 | Complete |
| CORE-02 | Phase 2 | Complete |
| CORE-03 | Phase 2 | Complete |
| CORE-04 | Phase 2 | Complete |
| CORE-05 | Phase 2 | Complete |
| CORE-06 | Phase 3 | Complete |
| LLM-01 | Phase 1 | Complete |
| LLM-02 | Phase 1 | Complete |
| LLM-03 | Phase 1 | Complete |
| LLM-04 | Phase 1 | Complete |
| SESS-01 | Phase 2 | Complete |
| SESS-02 | Phase 2 | Complete |
| SESS-03 | Phase 2 | Complete |
| PROG-01 | Phase 2 | Complete |
| SEC-01 | Phase 1 | Complete |
| SEC-02 | Phase 4 | Complete |
| SEC-03 | Phase 4 | Complete |
| QSTR-01 | Phase 3 | Complete |
| QSTR-02 | Phase 3 | Complete |
| QSTR-03 | Phase 2 | Complete |
| DEMO-01 | Phase 4 | Pending |
| DEMO-02 | Phase 4 | Pending |
| DEMO-03 | Phase 4 | Pending |

**Coverage:**
- v1 requirements: 22 total
- Mapped to phases: 22
- Unmapped: 0

---
*Requirements defined: 2026-03-08*
*Last updated: 2026-03-08 after roadmap creation*

# llmqa

## What This Is

A Go library that turns LLM interactions into structured, goal-driven questionnaires. It sits between a backend API and an LLM provider (OpenRouter), managing multi-turn conversation sessions where the LLM asks questions (freeform text or multiple choice) to fulfill defined questionnaire goals. The library tracks overall progress toward goal completion and enforces prompt injection prevention through strict system prompt isolation.

## Core Value

Users can define questionnaire goals in plain text, and the library drives a structured conversation to fulfill those goals — safely, with progress tracking, and with clean structured output.

## Requirements

### Validated

(None yet — ship to validate)

### Active

- [ ] Define questionnaire goals as freeform text
- [ ] Define optional predefined questions with configurable behavior (guidance-only, contextual, prioritized)
- [ ] Configure whether LLM can generate its own questions or only use predefined ones
- [ ] Submit answers via single `Submit(answer)` method returning next questions + progress
- [ ] Each turn returns either freeform text input or multiple choice questions (not mixed)
- [ ] Configurable max options for multiple choice questions
- [ ] Overall progress percentage (0-100%) toward all goals
- [ ] Auto-finalize when progress reaches 100%, with option for caller to finalize prematurely
- [ ] Completion returns both structured result data and LLM-generated summary
- [ ] Session persistence via Redis using github.com/mxcd/go-cache
- [ ] Concurrent sessions keyed by session ID
- [ ] Prompt injection prevention through strict system prompt isolation
- [ ] Structured LLM output enforced via JSON schema (OpenRouter structured output)
- [ ] Retry with exponential backoff on LLM API failures, error after exhaustion
- [ ] OpenRouter as first built-in provider via github.com/revrost/openrouter-go
- [ ] Provider interface for pluggable LLM backends
- [ ] Provider selection via enum configuration
- [ ] Demo server with server-rendered web UI (Go templates + HTMX)
- [ ] Demo UI for configuring questionnaire goal text
- [ ] Demo UI for testing questionnaire flow end-to-end
- [ ] Production-ready: docs, tests, prompt injection hardening, examples

### Out of Scope

- Mobile or native clients — library is backend-only
- Real-time streaming of LLM responses — request/response model
- Built-in user authentication — caller manages auth
- Database persistence beyond Redis — caller can implement interface
- Mixed question types in a single turn — one type per turn by design

## Context

- Go 1.25 (intentionally targeting upcoming release)
- OpenRouter SDK: github.com/revrost/openrouter-go (unofficial)
- Session cache: github.com/mxcd/go-cache (Redis-backed)
- Library is consumed by backend APIs (REST/gRPC) that relay questions to a frontend
- Prompt injection prevention is a first-class concern — system prompt isolation keeps questionnaire goals and internal instructions sealed from user input
- LLM structured output (JSON schema mode) ensures responses are parseable and conform to the expected question/progress format

## Constraints

- **LLM Provider**: OpenRouter as primary, interface-based for extensibility
- **Go version**: 1.25 (per go.mod)
- **Session storage**: Redis via go-cache as default implementation
- **Structured output**: JSON schema enforcement for LLM responses

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Single Submit() method API | Simpler caller integration — no start/continue distinction | — Pending |
| One question type per turn | Reduces UI complexity, cleaner UX | — Pending |
| System prompt isolation for injection prevention | Clean separation without input sanitization overhead | — Pending |
| Server-rendered demo UI (Go templates + HTMX) | Embeddable in Go binary, no separate frontend build | — Pending |
| Configurable predefined question behavior | Flexibility for different use cases (strict vs adaptive) | — Pending |
| OpenRouter first, interface for others | Ship fast with one provider, extensible later | — Pending |

---
*Last updated: 2026-03-08 after initialization*

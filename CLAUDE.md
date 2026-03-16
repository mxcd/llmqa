# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`llmqa` is a Go library for driving LLM-powered conversational questionnaires. Given a goal description and a target result schema (Go struct), it conducts a multi-turn conversation via an LLM to collect structured data. The LLM asks one question at a time — either freeform or multiple choice (always with an "Other" option) — and auto-finalizes when it has enough data to populate the result schema.

## Commands

```bash
# Run all tests (library + demo)
go test ./...

# Run a single test
go test -run TestSubmitAnswer ./cmd/demo/

# Run library tests only
go test .

# Build the demo server
go build -o demo ./cmd/demo/

# Run the demo server (requires OPENROUTER_API_KEY env var and Redis)
OPENROUTER_API_KEY=... ./demo
```

## Architecture

### Core Library (root package `llmqa`)

The library follows a **Provider → Engine → Session** architecture:

- **`Provider` interface** (`provider.go`): Single-method `GenerateQuestions` abstraction over LLM backends. Only implementation is `OpenRouterProvider` (`openrouter.go`), which uses structured JSON output with the `go-openrouter` SDK.
- **`Engine`** (`engine.go`): Orchestrates multi-turn sessions. `Start()` creates a session with a UUID, `Submit()` processes answers and advances the conversation, auto-finalizes at 100% progress. Uses functional options (`options.go`).
- **`Store` interface** (`store.go`): Abstracts session persistence. Two implementations: `MemoryStore` (in-memory, no dependencies) and `RedisStore` (`redis_store.go`, wraps `mxcd/go-cache`).
- **`Session`** (`session.go`): Persisted state including conversation history and progress.
- **Prompt system** (`prompt.go`): Builds system prompts with prompt isolation (SEC-01) — user input never enters system prompt construction.
- **Schema** (`schema.go`): Reflects Go structs into JSON schemas at runtime using `go-openrouter/jsonschema`.
- **Retry** (`retry.go`): Generic retry with exponential backoff via `cenkalti/backoff`. Non-retryable on 4xx (except 429).

### Demo Server (`cmd/demo/`)

HTMX-based web UI with embedded templates and static assets (`go:embed`). Uses `mxcd/go-config` for env-based configuration. Presets define goal+schema combinations (`presets.go`).

## Conventions

- All errors are prefixed with `llmqa:` for grep-ability
- Functional options pattern for both `Engine` and `OpenRouterProvider`
- Library tests use `MemoryStore`; Redis round-trip tests use `miniredis`
- Session serialization uses msgpack tags, API types use JSON tags
- `TurnResponse` is the LLM's structured output shape; `SubmitResponse` is the caller-facing response
- Config uses `mxcd/go-config` with env vars (supports `.env` files)

## Commits

- NEVER add a "Co-Authored-By" line to commit messages

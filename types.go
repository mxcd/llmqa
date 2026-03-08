// Package llmqa provides a Go library for driving LLM-powered questionnaires
// from goal definitions to structured results.
package llmqa

import "encoding/json"

// QuestionType distinguishes freeform from multiple-choice questions.
type QuestionType string

const (
	// QuestionTypeFreeform indicates an open-ended text question.
	QuestionTypeFreeform QuestionType = "freeform"
	// QuestionTypeMultipleChoice indicates a question with predefined options.
	QuestionTypeMultipleChoice QuestionType = "multiple_choice"
)

// QuestionMode defines how the LLM should treat a predefined question.
type QuestionMode string

const (
	// ModeGuidance is a soft suggestion -- LLM may rephrase, split, merge, or skip.
	ModeGuidance QuestionMode = "guidance"
	// ModeContextual means the LLM must ask about the topic but adapts wording and timing.
	ModeContextual QuestionMode = "contextual"
	// ModePrioritized means the LLM asks these topics first, before generating its own.
	ModePrioritized QuestionMode = "prioritized"
)

// GenerationStrategy controls how questions are generated relative to predefined questions.
type GenerationStrategy string

const (
	// StrategyGenerate means the LLM generates all questions (default, backward compatible).
	StrategyGenerate GenerationStrategy = "generate"
	// StrategyPredefined means the LLM only asks from the predefined question list.
	StrategyPredefined GenerationStrategy = "predefined"
	// StrategyHybrid means the LLM mixes predefined and generated questions.
	StrategyHybrid GenerationStrategy = "hybrid"
)

// PredefinedQuestion wraps a Question with a behavioral mode for the LLM.
type PredefinedQuestion struct {
	Question `json:",inline" msgpack:",inline"`
	Mode     QuestionMode `json:"mode" msgpack:"mode"`
}

// Goal defines what a questionnaire aims to achieve.
type Goal struct {
	// Description is freeform text describing the questionnaire purpose.
	Description string
	// ResultSchema is an empty struct instance defining the structured output fields
	// the caller wants to extract. The library reflects on it to build a JSON schema.
	ResultSchema any
	// PredefinedQuestions is an optional list of questions the caller wants asked.
	PredefinedQuestions []PredefinedQuestion
	// Strategy controls how predefined questions interact with LLM-generated ones.
	Strategy GenerationStrategy
}

// Message represents a single message in a conversation history.
type Message struct {
	Role    string `json:"role" msgpack:"role"`
	Content string `json:"content" msgpack:"content"`
}

// Question represents a single question in a turn.
type Question struct {
	Text    string       `json:"text" msgpack:"text"`
	Type    QuestionType `json:"type" msgpack:"type"`
	Options []string     `json:"options,omitempty" msgpack:"options,omitempty"` // nil for freeform questions
}

// TurnResult holds the LLM-populated result data as raw JSON for later mapping.
type TurnResult struct {
	Data    json.RawMessage `json:"data"`
	Summary string          `json:"summary"`
}

// TurnResponse is what the LLM returns for each turn.
type TurnResponse struct {
	Questions        []Question  `json:"questions"`
	Progress         int         `json:"progress"`
	Result           *TurnResult `json:"result,omitempty"`
	CoveredQuestions []int       `json:"covered_questions,omitempty"`
}

// Result holds the final output of a completed questionnaire.
type Result struct {
	// Data is the caller's struct populated with extracted structured data.
	// When stored in a Session, this should be json.RawMessage for msgpack compatibility.
	Data any `msgpack:"data"`
	// Summary is a detailed LLM-generated markdown narrative of what was learned.
	Summary string `msgpack:"summary"`
}

// SubmitResponse is returned from Engine.Submit with the next questions, progress, and optional result.
type SubmitResponse struct {
	Questions []Question `json:"questions"`
	Progress  int        `json:"progress"`
	Done      bool       `json:"done"`
	Result    *Result    `json:"result,omitempty"`
}

// GenerateRequest holds everything needed for a single LLM generation call.
type GenerateRequest struct {
	// Goal is the questionnaire goal for this request.
	Goal *Goal
	// Messages is the conversation history with typed role/content pairs.
	Messages []Message
	// ResultSchemaJSON is the pre-generated JSON schema for the result.
	ResultSchemaJSON json.RawMessage
	// SystemPrompt overrides the default buildSystemPrompt output when set.
	// Used by the engine for finalization prompts.
	SystemPrompt string
}

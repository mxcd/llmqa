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

// Goal defines what a questionnaire aims to achieve.
type Goal struct {
	// Description is freeform text describing the questionnaire purpose.
	Description string
	// ResultSchema is an empty struct instance defining the structured output fields
	// the caller wants to extract. The library reflects on it to build a JSON schema.
	ResultSchema any
}

// Question represents a single question in a turn.
type Question struct {
	Text    string       `json:"text"`
	Type    QuestionType `json:"type"`
	Options []string     `json:"options,omitempty"` // nil for freeform questions
}

// TurnResponse is what the LLM returns for each turn.
type TurnResponse struct {
	Questions []Question `json:"questions"`
}

// Result holds the final output of a completed questionnaire.
type Result struct {
	// Data is the caller's struct populated with extracted structured data.
	Data any
	// Summary is a detailed LLM-generated markdown narrative of what was learned.
	Summary string
}

// GenerateRequest holds everything needed for a single LLM generation call.
type GenerateRequest struct {
	// Goal is the questionnaire goal for this request.
	Goal *Goal
	// Messages is the conversation history. Typed as []any for now;
	// will be typed properly when OpenRouter types are available.
	Messages []any
	// ResultSchemaJSON is the pre-generated JSON schema for the result.
	ResultSchemaJSON json.RawMessage
}

package llmqa

import (
	"encoding/json"
	"time"
)

// SessionStatus represents the lifecycle state of a questionnaire session.
type SessionStatus string

const (
	// SessionStatusActive indicates the session is accepting answers.
	SessionStatusActive SessionStatus = "active"
	// SessionStatusDone indicates the session has been finalized with a result.
	SessionStatusDone SessionStatus = "done"
)

// Session holds the complete state of a questionnaire session for Redis persistence.
// All fields use msgpack tags for serialization via go-cache.
type Session struct {
	ID               string          `msgpack:"id"`
	GoalDescription  string          `msgpack:"goal_description"`
	ResultSchemaJSON json.RawMessage `msgpack:"result_schema_json"`
	Messages         []Message       `msgpack:"messages"`
	Progress         int             `msgpack:"progress"`
	Status           SessionStatus   `msgpack:"status"`
	LastQuestions       []Question           `msgpack:"last_questions"`
	Result              *Result              `msgpack:"result,omitempty"`
	CreatedAt           time.Time            `msgpack:"created_at"`
	PredefinedQuestions []PredefinedQuestion  `msgpack:"predefined_questions,omitempty"`
	Strategy            GenerationStrategy   `msgpack:"strategy,omitempty"`
	CoveredQuestions    []int                `msgpack:"covered_questions,omitempty"`
}

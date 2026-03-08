package llmqa

import (
	"encoding/json"
	"errors"
	"reflect"

	"github.com/revrost/go-openrouter/jsonschema"
)

// GenerateSchema produces a JSON schema from a Go struct value at runtime.
// The input must be a non-nil struct value (or pointer to struct).
// It uses the go-openrouter jsonschema package for reflection-based schema generation.
func GenerateSchema(v any) (json.RawMessage, error) {
	if v == nil {
		return nil, errors.New("llmqa: cannot generate schema from nil value")
	}

	// Ensure we handle pointer types by dereferencing to the underlying type.
	rt := reflect.TypeOf(v)
	if rt.Kind() == reflect.Ptr {
		if reflect.ValueOf(v).IsNil() {
			return nil, errors.New("llmqa: cannot generate schema from nil pointer")
		}
		rt = rt.Elem()
	}

	if rt.Kind() != reflect.Struct {
		return nil, errors.New("llmqa: GenerateSchema requires a struct value")
	}

	def, err := jsonschema.GenerateSchemaForType(v)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(def)
	if err != nil {
		return nil, err
	}

	return json.RawMessage(data), nil
}

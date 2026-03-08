package llmqa

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGenerateSchemaFromStruct(t *testing.T) {
	type TestProfile struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	schema, err := GenerateSchema(TestProfile{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(schema, &parsed); err != nil {
		t.Fatalf("schema is not valid JSON: %v", err)
	}

	raw := string(schema)
	if !strings.Contains(raw, "properties") {
		t.Error("schema missing 'properties'")
	}
	if !strings.Contains(raw, "name") {
		t.Error("schema missing field 'name'")
	}
	if !strings.Contains(raw, "age") {
		t.Error("schema missing field 'age'")
	}
}

func TestGenerateSchemaNestedStruct(t *testing.T) {
	type Address struct {
		Street string `json:"street"`
		City   string `json:"city"`
	}
	type Person struct {
		Name    string  `json:"name"`
		Address Address `json:"address"`
	}

	schema, err := GenerateSchema(Person{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(schema, &parsed); err != nil {
		t.Fatalf("schema is not valid JSON: %v", err)
	}

	raw := string(schema)
	if !strings.Contains(raw, "address") {
		t.Error("schema missing nested 'address' field")
	}
	if !strings.Contains(raw, "street") {
		t.Error("schema missing nested 'street' field")
	}
	if !strings.Contains(raw, "city") {
		t.Error("schema missing nested 'city' field")
	}
}

func TestGenerateSchemaNilReturnsError(t *testing.T) {
	_, err := GenerateSchema(nil)
	if err == nil {
		t.Error("expected error for nil input, got nil")
	}
}

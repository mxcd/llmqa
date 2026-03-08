package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/alicebob/miniredis/v2"
	cache "github.com/mxcd/go-cache"
	"github.com/mxcd/llmqa"
	"github.com/redis/go-redis/v9"
)

// demoMockProvider implements llmqa.Provider for demo handler tests.
type demoMockProvider struct {
	responses []*llmqa.TurnResponse
	callIndex int
	mu        sync.Mutex
}

func (m *demoMockProvider) GenerateQuestions(ctx context.Context, req *llmqa.GenerateRequest) (*llmqa.TurnResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.callIndex >= len(m.responses) {
		return nil, fmt.Errorf("mock provider: no more responses (call %d)", m.callIndex)
	}
	resp := m.responses[m.callIndex]
	m.callIndex++
	return resp, nil
}

func setupTestEngine(t *testing.T, responses []*llmqa.TurnResponse) *llmqa.Engine {
	t.Helper()
	s := miniredis.RunT(t)

	store, err := cache.NewRedisStorageBackend[string, llmqa.Session](
		&cache.RedisStorageBackendOptions[string]{
			RedisOptions: &redis.Options{Addr: s.Addr()},
			KeyPrefix:    "llmqa:test:session",
			TTL:          0,
			CacheKey:     &cache.StringCacheKey{},
		},
	)
	if err != nil {
		t.Fatalf("failed to create test store: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	provider := &demoMockProvider{responses: responses}
	return llmqa.NewEngine(provider, store, llmqa.WithInputScanning(false), llmqa.WithOutputValidation(false))
}

func setupTestTemplate(t *testing.T) *template.Template {
	t.Helper()
	funcMap := template.FuncMap{
		"formatJSON": func(data any) string {
			if data == nil {
				return "{}"
			}
			if raw, ok := data.(json.RawMessage); ok {
				var pretty json.RawMessage
				if err := json.Unmarshal(raw, &pretty); err == nil {
					b, _ := json.MarshalIndent(pretty, "", "  ")
					return string(b)
				}
				return string(raw)
			}
			b, err := json.MarshalIndent(data, "", "  ")
			if err != nil {
				return fmt.Sprintf("%v", data)
			}
			return string(b)
		},
	}
	tmpl := template.Must(template.New("").Funcs(funcMap).ParseFS(templateFS, "templates/*.html"))
	return tmpl
}

func TestServerIndex(t *testing.T) {
	engine := setupTestEngine(t, nil)
	tmpl := setupTestTemplate(t)

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex(tmpl))

	ts := httptest.NewServer(mux)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("GET / failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read body: %v", err)
	}

	html := string(bodyBytes)
	if !strings.Contains(html, "llmqa Demo") {
		t.Error("expected body to contain 'llmqa Demo'")
	}
	if !strings.Contains(html, "Job Profile") {
		t.Error("expected body to contain 'Job Profile' preset")
	}

	_ = engine // engine created for completeness but index doesn't use it
}

func TestStartSession(t *testing.T) {
	engine := setupTestEngine(t, []*llmqa.TurnResponse{
		{
			Questions: []llmqa.Question{
				{Text: "What is your job title?", Type: llmqa.QuestionTypeFreeform},
			},
			Progress: 10,
		},
	})
	tmpl := setupTestTemplate(t)

	mux := http.NewServeMux()
	mux.HandleFunc("/start", handleStart(engine, tmpl))

	ts := httptest.NewServer(mux)
	defer ts.Close()

	form := url.Values{}
	form.Set("preset", "0")

	resp, err := http.PostForm(ts.URL+"/start", form)
	if err != nil {
		t.Fatalf("POST /start failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read body: %v", err)
	}

	html := string(bodyBytes)
	if !strings.Contains(html, "session_id") {
		t.Error("expected response to contain session_id")
	}
	if !strings.Contains(html, "What is your job title?") {
		t.Error("expected response to contain the first question")
	}
}

func TestSubmitAnswer(t *testing.T) {
	engine := setupTestEngine(t, []*llmqa.TurnResponse{
		// Response for Start
		{
			Questions: []llmqa.Question{
				{Text: "What is your job title?", Type: llmqa.QuestionTypeFreeform},
			},
			Progress: 10,
		},
		// Response for Submit
		{
			Questions: []llmqa.Question{
				{Text: "What industry?", Type: llmqa.QuestionTypeFreeform},
			},
			Progress: 40,
		},
	})
	tmpl := setupTestTemplate(t)

	// Start a session first
	goal := &llmqa.Goal{
		Description:  Presets[0].Description,
		ResultSchema: Presets[0].ResultSchema,
	}
	sessionID, _, err := engine.Start(context.Background(), goal)
	if err != nil {
		t.Fatalf("engine.Start failed: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/submit", handleSubmit(engine, tmpl))

	ts := httptest.NewServer(mux)
	defer ts.Close()

	form := url.Values{}
	form.Set("session_id", sessionID)
	form.Set("answer", "Software Engineer")

	resp, err := http.PostForm(ts.URL+"/submit", form)
	if err != nil {
		t.Fatalf("POST /submit failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read body: %v", err)
	}

	html := string(bodyBytes)
	if !strings.Contains(html, "chat-bubble user") {
		t.Error("expected response to contain user chat bubble")
	}
	if !strings.Contains(html, "What industry?") {
		t.Error("expected response to contain next question")
	}
}

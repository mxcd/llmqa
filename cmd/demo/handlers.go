package main

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mxcd/llmqa"
)

// llmTimeout is the maximum time we allow for an LLM call.
// This is independent of the HTTP client's context so a browser
// disconnect does not cancel an in-flight LLM request.
const llmTimeout = 120 * time.Second

// indexData holds the data passed to the index template.
type indexData struct {
	Presets []Preset
	Models  []Model
}

// chatData holds the data passed to the chat and chat-turn templates.
type chatData struct {
	SessionID       string
	Model           string
	Message         string
	CurrentQuestion *llmqa.Question
	Progress        int
	Answer          string
	Done            bool
	Result          *llmqa.Result
}

// buildMessage combines multiple questions into a single conversational message.
func buildMessage(questions []llmqa.Question) string {
	if len(questions) == 0 {
		return ""
	}
	parts := make([]string, len(questions))
	for i, q := range questions {
		parts[i] = q.Text
	}
	return strings.Join(parts, "\n")
}

// handleIndex renders the goal selection page.
func handleIndex(tmpl *template.Template, models []Model) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := indexData{Presets: Presets, Models: models}
		if err := tmpl.ExecuteTemplate(w, "layout.html", data); err != nil {
			log.Printf("template error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
	}
}

// handleStart creates a new questionnaire session and renders the chat UI.
func handleStart(engines map[string]*llmqa.Engine, defaultModel string, tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		presetVal := r.FormValue("preset")
		customGoal := r.FormValue("custom_goal")
		model := r.FormValue("model")
		language := r.FormValue("language")

		if model == "" {
			model = defaultModel
		}
		engine, ok := engines[model]
		if !ok {
			http.Error(w, "invalid model", http.StatusBadRequest)
			return
		}

		var goal llmqa.Goal
		if presetVal == "custom" {
			if customGoal == "" {
				http.Error(w, "custom goal text is required", http.StatusBadRequest)
				return
			}
			goal = llmqa.Goal{
				Description:  customGoal,
				ResultSchema: GenericResult{},
				Language:     language,
			}
		} else {
			idx, err := strconv.Atoi(presetVal)
			if err != nil || idx < 0 || idx >= len(Presets) {
				http.Error(w, "invalid preset", http.StatusBadRequest)
				return
			}
			goal = llmqa.Goal{
				Description:  Presets[idx].Description,
				ResultSchema: Presets[idx].ResultSchema,
				Language:     language,
			}
		}

		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), llmTimeout)
		defer cancel()

		sessionID, resp, err := engine.Start(ctx, &goal)
		if err != nil {
			log.Printf("engine.Start error: %v", err)
			http.Error(w, "failed to start session", http.StatusInternalServerError)
			return
		}

		var currentQ *llmqa.Question
		if len(resp.Questions) > 0 {
			currentQ = &resp.Questions[0]
		}

		message := resp.Message
		if message == "" {
			message = buildMessage(resp.Questions)
		}

		data := chatData{
			SessionID:       sessionID,
			Model:           model,
			Message:         message,
			CurrentQuestion: currentQ,
			Progress:        resp.Progress,
		}

		if err := tmpl.ExecuteTemplate(w, "chat", data); err != nil {
			log.Printf("template error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
	}
}

// handleSubmit processes an answer and renders the next chat turn fragment.
func handleSubmit(engines map[string]*llmqa.Engine, defaultModel string, tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		sessionID := r.FormValue("session_id")
		answer := r.FormValue("answer")
		model := r.FormValue("model")

		if sessionID == "" || answer == "" {
			http.Error(w, "session_id and answer are required", http.StatusBadRequest)
			return
		}

		if model == "" {
			model = defaultModel
		}
		engine, ok := engines[model]
		if !ok {
			http.Error(w, "invalid model", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), llmTimeout)
		defer cancel()

		resp, err := engine.Submit(ctx, sessionID, answer)
		if err != nil {
			log.Printf("engine.Submit error: %v", err)
			data := struct{ Error string }{Error: err.Error()}
			if tmplErr := tmpl.ExecuteTemplate(w, "error", data); tmplErr != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		var currentQ *llmqa.Question
		if len(resp.Questions) > 0 {
			currentQ = &resp.Questions[0]
		}

		message := resp.Message
		if message == "" {
			message = buildMessage(resp.Questions)
		}

		data := chatData{
			SessionID:       sessionID,
			Model:           model,
			Message:         message,
			CurrentQuestion: currentQ,
			Progress:        resp.Progress,
			Answer:          answer,
			Done:            resp.Done,
			Result:          resp.Result,
		}

		if err := tmpl.ExecuteTemplate(w, "chat-turn", data); err != nil {
			log.Printf("template error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
	}
}

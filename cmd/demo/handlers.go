package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"

	"github.com/mxcd/llmqa"
)

// indexData holds the data passed to the index template.
type indexData struct {
	Presets []Preset
}

// chatData holds the data passed to the chat and chat-turn templates.
type chatData struct {
	SessionID       string
	Questions       []llmqa.Question
	CurrentQuestion *llmqa.Question
	Progress        int
	Answer          string
	Done            bool
	Result          *llmqa.Result
}

// handleIndex renders the goal selection page.
func handleIndex(tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := indexData{Presets: Presets}
		if err := tmpl.ExecuteTemplate(w, "layout.html", data); err != nil {
			log.Printf("template error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
	}
}

// handleStart creates a new questionnaire session and renders the chat UI.
func handleStart(engine *llmqa.Engine, tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		presetVal := r.FormValue("preset")
		customGoal := r.FormValue("custom_goal")

		var goal llmqa.Goal
		if presetVal == "custom" {
			if customGoal == "" {
				http.Error(w, "custom goal text is required", http.StatusBadRequest)
				return
			}
			goal = llmqa.Goal{
				Description:  customGoal,
				ResultSchema: GenericResult{},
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
			}
		}

		sessionID, questions, err := engine.Start(r.Context(), &goal)
		if err != nil {
			log.Printf("engine.Start error: %v", err)
			http.Error(w, "failed to start session", http.StatusInternalServerError)
			return
		}

		var currentQ *llmqa.Question
		if len(questions) > 0 {
			currentQ = &questions[0]
		}

		data := chatData{
			SessionID:       sessionID,
			Questions:       questions,
			CurrentQuestion: currentQ,
			Progress:        0,
		}

		if err := tmpl.ExecuteTemplate(w, "chat", data); err != nil {
			log.Printf("template error: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
	}
}

// handleSubmit processes an answer and renders the next chat turn fragment.
func handleSubmit(engine *llmqa.Engine, tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		sessionID := r.FormValue("session_id")
		answer := r.FormValue("answer")

		if sessionID == "" || answer == "" {
			http.Error(w, "session_id and answer are required", http.StatusBadRequest)
			return
		}

		resp, err := engine.Submit(r.Context(), sessionID, answer)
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

		data := chatData{
			SessionID:       sessionID,
			Questions:       resp.Questions,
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

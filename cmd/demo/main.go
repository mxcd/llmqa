package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"

	"github.com/mxcd/go-config/config"
	"github.com/mxcd/llmqa"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

func main() {
	err := config.LoadConfig([]config.Value{
		config.String("OPENROUTER_API_KEY").NotEmpty().Sensitive(),
		config.Int("PORT").Default(8080),
	})
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	config.Print()

	apiKey := config.Get().String("OPENROUTER_API_KEY")
	port := config.Get().Int("PORT")

	store := llmqa.NewMemoryStore()
	engines := make(map[string]*llmqa.Engine, len(Models))
	for _, m := range Models {
		provider := llmqa.NewOpenRouterProvider(apiKey, llmqa.WithModel(m.ID))
		engines[m.ID] = llmqa.NewEngine(provider, store)
	}
	defaultModel := Models[0].ID

	funcMap := template.FuncMap{
		"formatJSON": func(data any) string {
			if data == nil {
				return "{}"
			}
			// Handle json.RawMessage directly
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

	staticSub, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatalf("failed to create static sub FS: %v", err)
	}

	http.HandleFunc("/", handleIndex(tmpl, Models))
	http.HandleFunc("/start", handleStart(engines, defaultModel, tmpl))
	http.HandleFunc("/submit", handleSubmit(engines, defaultModel, tmpl))
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))

	addr := fmt.Sprintf(":%d", port)
	log.Printf("starting demo server on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

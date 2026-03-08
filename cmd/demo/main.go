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
	cache "github.com/mxcd/go-cache"
	"github.com/mxcd/llmqa"
	"github.com/redis/go-redis/v9"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

func main() {
	err := config.LoadConfig([]config.Value{
		config.String("OPENROUTER_API_KEY").NotEmpty().Sensitive(),
		config.String("REDIS_URL").Default("localhost:6379"),
		config.Int("PORT").Default(8080),
	})
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	config.Print()

	apiKey := config.Get().String("OPENROUTER_API_KEY")
	redisURL := config.Get().String("REDIS_URL")
	port := config.Get().Int("PORT")

	provider := llmqa.NewOpenRouterProvider(apiKey)

	store, err := cache.NewRedisStorageBackend[string, llmqa.Session](
		&cache.RedisStorageBackendOptions[string]{
			RedisOptions: &redis.Options{Addr: redisURL},
			KeyPrefix:    "llmqa:session",
			TTL:          0,
			CacheKey:     &cache.StringCacheKey{},
		},
	)
	if err != nil {
		log.Fatalf("failed to create redis store: %v", err)
	}
	defer store.Close()

	engine := llmqa.NewEngine(provider, store)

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

	http.HandleFunc("/", handleIndex(tmpl))
	http.HandleFunc("/start", handleStart(engine, tmpl))
	http.HandleFunc("/submit", handleSubmit(engine, tmpl))
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))

	addr := fmt.Sprintf(":%d", port)
	log.Printf("starting demo server on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

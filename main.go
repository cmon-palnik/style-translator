// Command style-intent-translator runs the HTTP server for the Style & Intent
// Translator, a stateless service that rewrites text into a chosen
// communication archetype.
package main

import (
	"bufio"
	"embed"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"style-intent-translator/server"
)

// frontendFS holds the single-page UI, compiled straight into the binary so
// the whole application ships as one self-contained executable.
//
//go:embed frontend
var frontendFS embed.FS

func main() {
	if err := loadEnv(".env"); err != nil {
		log.Fatalf("loading .env: %v", err)
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" || apiKey == placeholderAPIKey {
		log.Fatal("OPENAI_API_KEY is not set: copy .env.example to .env and add your key")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	maxRequestBytes := int64(maxRequestSizeKB()) * 1024

	mux := http.NewServeMux()

	// Streaming translation API. Go 1.22's method-aware patterns reject any
	// verb other than POST automatically.
	mux.HandleFunc("POST /api/translate", server.TranslateHandler(server.NewOpenAIStreamFunc(apiKey), maxRequestBytes))

	// The style catalogue the frontend builds its picker and slider from.
	mux.HandleFunc("GET /api/styles", server.StylesHandler())

	// Serve the embedded single-page UI from the site root.
	staticAssets, err := fs.Sub(frontendFS, "frontend")
	if err != nil {
		log.Fatalf("preparing embedded assets: %v", err)
	}
	mux.Handle("/", http.FileServer(http.FS(staticAssets)))

	// Explicit timeouts guard against slow-client connection exhaustion. There
	// is deliberately no WriteTimeout: it would cut off long SSE streams, which
	// the handler bounds itself with a per-request deadline.
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	log.Printf("Style & Intent Translator listening on http://localhost%s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

// placeholderAPIKey is the dummy value shipped in .env.example. Refusing it at
// startup turns a confusing runtime "translation failed" into a clear message.
const placeholderAPIKey = "sk-replace-with-your-key"

// defaultMaxRequestKB is the request-body size limit (in kilobytes) applied
// when MAX_REQUEST_SIZE_KB is unset or invalid.
const defaultMaxRequestKB = 64

// maxRequestSizeKB reads the configured request-body limit in kilobytes from
// the environment, falling back to defaultMaxRequestKB when the variable is
// missing, non-numeric, or not positive.
func maxRequestSizeKB() int {
	raw := os.Getenv("MAX_REQUEST_SIZE_KB")
	if raw == "" {
		return defaultMaxRequestKB
	}
	kb, err := strconv.Atoi(raw)
	if err != nil || kb <= 0 {
		log.Printf("MAX_REQUEST_SIZE_KB=%q is invalid; falling back to %d", raw, defaultMaxRequestKB)
		return defaultMaxRequestKB
	}
	return kb
}

// loadEnv reads KEY=VALUE pairs from path into the process environment. A
// missing file is not an error — production environments often set the
// variables directly. Variables already present in the environment are left
// untouched, so real configuration always wins over the file.
func loadEnv(path string) error {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return scanner.Err()
}

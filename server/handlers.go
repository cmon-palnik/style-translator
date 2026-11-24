package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	openai "github.com/sashabaranov/go-openai"
)

// DefaultModel is the OpenAI chat model used to rewrite messages.
const DefaultModel = openai.GPT4oMini

// maxInputChars caps the raw message length accepted by TranslateHandler. It
// guards the OpenAI API against oversized-payload abuse, as required by the
// project's backend-security rules.
const maxInputChars = 2000

// maxOutputTokens caps the length of a single rewrite, so one request cannot
// run up an unbounded completion bill. A response that hits the cap is
// reported as an error rather than delivered silently truncated.
const maxOutputTokens = 2048

// streamTimeout bounds a whole translation, including a stalled upstream.
// It is a variable only so tests can shorten it.
var streamTimeout = 90 * time.Second

// StreamFunc abstracts a streaming LLM call. It rewrites the (system, user)
// prompt pair and delivers each response token through emit. It must return
// promptly once ctx is cancelled; a nil return signals a clean completion.
//
// Injecting this function keeps TranslateHandler testable: production code
// passes NewOpenAIStreamFunc, while tests pass a deterministic fake.
type StreamFunc func(ctx context.Context, system, user string, emit func(token string) error) error

// translateRequest is the JSON body accepted by POST /api/translate.
type translateRequest struct {
	Text      string `json:"text"`
	Style     string `json:"style"`
	Intensity int    `json:"intensity"`
}

// catalogueResponse is the JSON body served by GET /api/styles. Serving the
// catalogue from the backend keeps the picker and the slider labels from
// drifting away from the styles the server actually accepts.
type catalogueResponse struct {
	Families []Family `json:"families"`
	Styles   []Style  `json:"styles"`
}

// StylesHandler serves the style catalogue. It is a pure read of package-level
// data, so there is nothing to inject and nothing to fail at runtime.
func StylesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		payload := catalogueResponse{Families: Families(), Styles: Styles()}
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			// The status line is already committed, so this can only be
			// logged — the client will see a truncated body.
			log.Printf("styles: encoding catalogue: %v", err)
		}
	}
}

// sseEvent is the JSON payload carried by each Server-Sent Event. Exactly one
// field is meaningful per event; omitempty keeps the wire format compact.
type sseEvent struct {
	Token string `json:"token,omitempty"`
	Done  bool   `json:"done,omitempty"`
	Error string `json:"error,omitempty"`
}

// TranslateHandler returns the POST /api/translate handler. It decodes the
// request, builds the prompts via BuildPrompt, and streams the rewritten
// message back to the client as Server-Sent Events. The streaming LLM call is
// injected via stream so the handler can be exercised without a real API key;
// maxBytes caps the accepted request-body size to guard against abuse.
func TranslateHandler(stream StreamFunc, maxBytes int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Cap the request body before reading it, so an oversized payload is
		// rejected instead of being buffered into memory.
		r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

		var req translateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				http.Error(w, fmt.Sprintf("request body must not exceed %d bytes", maxBytes), http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "invalid JSON request body", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(req.Text) == "" {
			http.Error(w, `field "text" must not be empty`, http.StatusBadRequest)
			return
		}
		if utf8.RuneCountInString(req.Text) > maxInputChars {
			http.Error(w, fmt.Sprintf(`field "text" must not exceed %d characters`, maxInputChars), http.StatusBadRequest)
			return
		}

		// Build the prompts before touching the response: once the SSE headers
		// are written the status code is committed, and a rejected style could
		// no longer be reported as a 400.
		system, user, err := BuildPrompt(req.Text, req.Style, req.Intensity)
		if err != nil {
			if errors.Is(err, ErrUnknownStyle) || errors.Is(err, ErrInvalidIntensity) {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			log.Printf("translate: building prompt: %v", err)
			http.Error(w, "could not build the translation prompt", http.StatusInternalServerError)
			return
		}

		// SSE needs a response writer we can flush after every token.
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming is not supported by this server", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		// Stops a reverse proxy (nginx and friends) from buffering the stream
		// into one delayed blob.
		w.Header().Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
		flusher.Flush()

		// emit pushes one token to the client and bails out early if the
		// client has already disconnected.
		ctx, cancel := context.WithTimeout(r.Context(), streamTimeout)
		defer cancel()

		emit := func(token string) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := writeSSE(w, sseEvent{Token: token}); err != nil {
				return err
			}
			flusher.Flush()
			return nil
		}

		switch err := stream(ctx, system, user, emit); {
		case err == nil:
			if writeErr := writeSSE(w, sseEvent{Done: true}); writeErr != nil {
				log.Printf("translate: writing done event: %v", writeErr)
				return
			}
			flusher.Flush()
		case r.Context().Err() != nil:
			// The client went away mid-stream; there is nobody left to notify.
			log.Print("translate: request cancelled by client")
		default:
			log.Printf("translate: stream failed: %v", err)
			if writeErr := writeSSE(w, sseEvent{Error: "translation failed, please try again"}); writeErr != nil {
				log.Printf("translate: writing error event: %v", writeErr)
				return
			}
			flusher.Flush()
		}
	}
}

// writeSSE marshals payload and writes it as a single Server-Sent Event frame.
func writeSSE(w io.Writer, payload sseEvent) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "data: %s\n\n", data)
	return err
}

// NewOpenAIStreamFunc returns a StreamFunc backed by the real OpenAI streaming
// ChatCompletion API, authenticated with apiKey.
func NewOpenAIStreamFunc(apiKey string) StreamFunc {
	client := openai.NewClient(apiKey)
	return func(ctx context.Context, system, user string, emit func(token string) error) error {
		stream, err := client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
			Model:     DefaultModel,
			Stream:    true,
			MaxTokens: maxOutputTokens,
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleSystem, Content: system},
				{Role: openai.ChatMessageRoleUser, Content: user},
			},
		})
		if err != nil {
			return fmt.Errorf("opening chat completion stream: %w", err)
		}
		defer stream.Close()

		for {
			response, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("receiving stream chunk: %w", err)
			}
			if len(response.Choices) == 0 {
				continue
			}
			choice := response.Choices[0]
			if choice.Delta.Content != "" {
				if err := emit(choice.Delta.Content); err != nil {
					return err
				}
			}
			if choice.FinishReason == openai.FinishReasonLength {
				return errors.New("response truncated at the output token limit")
			}
		}
	}
}

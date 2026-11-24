# Style & Intent Translator

> *You know what you want to say. Pick who you need to sound like.*

**Style & Intent Translator** rewrites any piece of text into a chosen **communication
archetype** — a specific social role, register and intent — while preserving your underlying
facts and goal. It is not a grammar fixer and not a generic "make it professional" button; it is
a tool for *deliberate register switching*.

Every request is defined by two controls:

1. **Style** — which archetype to speak as (11 styles in three families).
2. **Intensity** — how hard that archetype is applied (three steps, labelled per style).

The app is a single, stateless Go binary with an embedded vanilla-JS frontend. No database, no
build step, no frameworks.

---

## Quick Start

```sh
cp .env.example .env      # then put your OPENAI_API_KEY in .env
make run                  # or: go run main.go
```

Open **http://localhost:8080**.

Requirements: Go 1.22+, an OpenAI API key, and (optionally) `make`.

### Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `OPENAI_API_KEY` | — (required) | Server-side credential. Never sent to the browser. |
| `PORT` | `8080` | Listen port. |
| `MAX_REQUEST_SIZE_KB` | `64` | Hard cap on the request body, enforced before JSON parsing. |

---

## Styles

| Family | Styles |
| --- | --- |
| **Translate for your audience** | Executive TL;DR · Engineering to Non-Tech (ELI5) · Sales-Ready / Hype · Legal Safe |
| **Difficult conversations** | Passive-Aggressive · Assertive / Boundary Setting · De-escalator / Mediator · Radical Candor |
| **Just for fun** | C-Level Buzzword Overload · Gen Z / Brainrot · Bureaucratic / Official |

The **intensity slider** always has three positions, but each style names them itself — e.g.
*Gentle → Full SBI → No sugar-coating* for Radical Candor, or *Light slang → Full Gen Z →
Brainrot* for Gen Z — so the control explains itself instead of asking you to interpret
"maximum". The full catalogue lives in [server/catalogue.go](server/catalogue.go) and is served
to the frontend by `GET /api/styles`, so the UI can never drift out of sync with the server.

## UX

- **Side-by-side workspace:** source text and style picker on the left, streamed result on the right.
- **Examples banner:** cycling Before/After examples, one per family.
- **Real-time streaming:** the rewrite is streamed token-by-token over Server-Sent Events.
- **One-click copy** with a self-dismissing toast.

---

## Architecture

- **Backend:** Go, standard library first (`http.ServeMux`, Go 1.22 method-aware routes). The only
  dependency is [go-openai](https://github.com/sashabaranov/go-openai).
- **Frontend:** one HTML page, Tailwind CSS via CDN, vanilla JavaScript. Embedded into the binary
  with `//go:embed`.
- **Flat layout:** `main.go` plus a single `server/` package. The streaming LLM call is injected
  as a plain `StreamFunc` value, which gives the tests a seam without an interface/mocks layer.

| Endpoint | Purpose |
| --- | --- |
| `GET /api/styles` | Read-only style catalogue (families, styles, per-style intensity labels). |
| `POST /api/translate` | Body: `{"text": "...", "style": "<style id>", "intensity": 1-3}`. Streams `text/event-stream`. |

**Prompt composition** ([server/prompt.go](server/prompt.go)) is layered, so style authors only
ever write the middle layer:

1. *Base system prompt* — invariant rules: preserve the facts, invent nothing, output the rewrite only.
2. *Style + intensity fragment* — from the catalogue.
3. *User text* — wrapped in `<source_text>` delimiters.

## Security & Resilience

1. **Key stays server-side.** `OPENAI_API_KEY` is never exposed to the frontend.
2. **Bounded requests.** `http.MaxBytesReader` caps the body (`413` when exceeded) before parsing;
   input is further limited to 2000 characters (rune count, `400` when exceeded).
3. **Strict validation.** Unknown style ids or out-of-range intensities return `400` — the server
   never silently substitutes a different style.
4. **Bounded spend.** The outbound LLM call is bound to the request context (closing the tab
   cancels the stream), capped at 90 seconds, and limited to 2048 output tokens. A rewrite that
   hits the cap is reported as an error instead of being delivered silently truncated.
5. **Slow-client protection.** The HTTP server sets read-header, read and idle timeouts. There
   is deliberately no write timeout, because it would cut off SSE streams.
6. **XSS-safe rendering.** Streamed text is written with `textContent` only, never `innerHTML`.
7. **Prompt injection is contained architecturally, not by delimiters.** The `<source_text>`
   wrapper (with any literal `<source_text>` tags stripped from user input) improves output
   quality but is not a security boundary. The model has no tools and no
   side effects and its output is rendered as inert text, so the worst outcome of a successful
   injection is a strange rewrite.

> There is no authentication or rate limiting. Anyone who can reach the server can spend your
> API quota. Put it behind a reverse proxy with auth/limits before exposing it publicly.

---

## Development

```sh
make test     # go mod tidy + go test -v ./...
make build    # test, then compile the single binary
make clean    # remove the binary
make help     # list targets
```

Tests live in [server/server_test.go](server/server_test.go): prompt building across the full style × intensity
matrix (33 combinations), rejection of unknown identifiers, catalogue integrity, and HTTP/SSE
integration tests via `httptest` with a fake LLM stream (including client-cancel and
upstream-timeout paths). No test calls the real OpenAI API.

## Project documents

- [SPEC.md](SPEC.md) — the product specification (authoritative).
- [CLAUDE.md](CLAUDE.md) — engineering rules given to the coding agent.
- [AI_DEVELOPMENT.md](AI_DEVELOPMENT.md) — how AI tooling was used to build this.

## Roadmap

Deferred on purpose (see *Out of Scope* in [SPEC.md](SPEC.md)):

- **Channel control** (Email / Slack / Social / Document).
- **Multi-turn refinement** ("make it 10% more subtle").
- **Circuit breaking / retries** around the OpenAI client.
- **Self-hosted Tailwind** (the CDN build is for prototyping and has no integrity pinning) and a
  Content-Security-Policy.
- **Structured logging** (`slog`) and request metrics.
- **Preference persistence** and a dark/light toggle.

## License

[MIT](LICENSE)

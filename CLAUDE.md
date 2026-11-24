# Claude Development Guide: Style & Intent Translator

Go backend plus a vanilla-JS frontend, shipped as one binary. [SPEC.md](SPEC.md) is the
authoritative product specification — read it before changing behaviour.

## Tech Stack Rules
- Backend: Go (latest stable). Idiomatic, standard library first (`http.ServeMux`, Go 1.22+
  method-aware routes). Keep dependencies to an absolute minimum.
- Frontend: HTML, Tailwind CSS (via CDN), and modern vanilla JavaScript. No build step.
- Packaging: embed `frontend/` into the binary with `embed.FS`.

## Code Quality & Philosophy
- No over-engineering: no complex structures, directory nests, or interfaces where a simple
  function or struct suffices. The streaming LLM call is an injected `StreamFunc` value, not an
  interface.
- Explicit error handling: every Go error is handled (`if err != nil`). Never discard one with `_`.
- Stateless: no database, session store, or external cache.
- Backend security:
  - `OPENAI_API_KEY` stays on the backend and never reaches the frontend.
  - Enforce the input limit (max 2000 characters) and the request-body cap in the handler before
    calling the LLM. Return 400 / 413 respectively.
  - Unknown style or intensity values are rejected with 400, never silently replaced.
- Frontend security: never use `innerHTML` for streamed model text or catalogue copy. Use
  `textContent` so anything the model emits is inert text.

## Layout
- `main.go` — wiring, env loading, embedded frontend.
- `server/catalogue.go` — the style catalogue (declarative data).
- `server/prompt.go` — `BuildPrompt`, the three-layer prompt assembly.
- `server/handlers.go` — `GET /api/styles`, `POST /api/translate` (SSE), OpenAI streaming client.
- `server/server_test.go` — unit and `httptest` integration tests.
- `frontend/` — `index.html`, `app.js`.

## Workflow
- Write tests before or alongside implementation. Prompt building is covered across the full
  style × intensity matrix; handlers are tested with a fake `StreamFunc`, never the real API.
- Adding a style is a content change in `server/catalogue.go`; the catalogue integrity tests must
  still pass.
- Provide clean, production-ready code with essential architectural comments, and always the
  accompanying tests.

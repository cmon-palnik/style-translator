# AI-Assisted Development Notes

How AI tools were used to build the Style & Intent Translator, and what kept the result
trustworthy.

## Workflow

Two AI roles, kept deliberately separate:

1. **Architect / reviewer (Gemini):** product and stack decisions, security review of the code
   the engineer produced.
2. **Engineer (Claude Code):** wrote the Go and JavaScript, test-first, inside constraints set by
   [CLAUDE.md](CLAUDE.md) and [SPEC.md](SPEC.md).

The human owned the decisions: scope, the design below, and what was and was not worth spending
API tokens on.

## Specification before code

[CLAUDE.md](CLAUDE.md) and [SPEC.md](SPEC.md) were written before any implementation. They fix
the boundaries the agent must stay inside:

- no over-engineering — a flat layout, no interface layers where a function value suffices;
- every Go error handled explicitly, never discarded with `_`;
- a stateless server: no database, sessions or cache;
- the API key stays on the backend; input is length-capped before the model is called;
- streamed model output is rendered with `textContent`, never `innerHTML`.

## Design: Style × Intensity

The central design decision was to model every request with just two controls:

- **Style** is declarative data ([server/catalogue.go](server/catalogue.go)): id, family, name,
  hint, prompt body, and three `{label, prompt fragment}` steps.
- **Intensity** is the only parameter that is genuinely orthogonal to every style, so it is the one
  global slider — but its labels are per-style, so the control explains itself.
- The catalogue is served via `GET /api/styles`, so the frontend renders whatever the server
  supports and cannot drift from it.

## Test-driven prompt logic

`BuildPrompt` was specified by tests first. The suite exercises all 33 style × intensity
combinations, rejects unknown styles and out-of-range intensities, and checks catalogue
integrity (every style has exactly three labelled steps). The HTTP layer is covered by
`httptest` integration tests that inject a fake `StreamFunc`, so the streaming path is tested
without network access or token spend.

## Review decisions worth recording

- **Fail loudly on bad input.** Unknown style/intensity returns `400`. Falling back to a default
  would hand the user text in a voice they did not choose.
- **`<source_text>` is not a security boundary.** It improves output quality, but containment of
  prompt injection is architectural: no tools, no side effects, inert-text rendering.
- **Request size is capped twice.** `http.MaxBytesReader` (→ `413`) protects memory before JSON
  parsing; the 2000-rune limit (→ `400`) protects token spend.
- **Streams are bound to the request context**, so a closed tab cancels the upstream call.

## What the tests do not cover

The automated tests never call the real OpenAI API. The live path through `NewOpenAIStreamFunc`
was verified separately by hand with a single real request.

## Takeaways

- A written spec and hard constraints did more to keep the agent on track than per-turn prompting.
- Making the catalogue data rather than code turned "add a style" into a content change.
- Injecting the LLM call as a function value kept the design flat *and* testable.

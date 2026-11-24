# Specification: "Style & Intent Translator"

## Goal
Build a lightweight, production-grade web application that rewrites any piece of text into a
chosen **communication archetype** — a specific social role, register, and intent — while
preserving the author's underlying facts and goal.

The product is not a grammar fixer and not a generic "make it professional" button. It is a
machine for *deliberate register switching*: the user knows **what** they want to say, and
picks **who they need to sound like** in a concrete business or personal situation.

## Core Concept: Two Axes
Every request is defined by exactly two controls:

1. **Style** — which archetype to speak as (11 styles, three families).
2. **Intensity** — how hard that archetype is applied (three steps).

Intensity is the only parameter genuinely orthogonal to every style, which is why it replaces
the audience/formality controls of earlier drafts. Crucially, its three steps are **not** labelled
generically: each style supplies its own labels and its own prompt fragments, so the control
explains itself in the user's terms rather than asking them to interpret "maximum".

## Style Catalogue

### Family 1 — "Translate for your audience"
Four styles that share one job: rendering your content for someone who is not you.

| Style | What it does |
| --- | --- |
| **Executive / Elevator Pitch (TL;DR)** | Compresses a rambling five-paragraph message into a few concrete sentences: the key takeaway plus a recommended decision for a CEO or manager. |
| **Engineering to Non-Tech (ELI5)** | Translates dense technical jargon, bug reports, or architecture notes into business benefits, analogies, and plain concepts for a client or the marketing team. |
| **Sales-Ready / Hype** | Turns a raw feature spec or project description into an exciting, persuasive sales blurb or LinkedIn post. |
| **Legal Safe / Risk Avoidance** | Converts loose promises and emotional declarations into cautious, non-committal language ("to the best of our knowledge", "at this time", "subject to conditions"). |

### Family 2 — "Difficult conversations"
Four ways to handle a conflict: dodge it coldly, hold your ground, defuse it, or say the hard
thing kindly. These cover the situations where people struggle to find words because they react
emotionally or anxiously.

| Style | What it does |
| --- | --- |
| **Passive-Aggressive / Subtly Cold** | Formally impeccably polite text that quietly sets hard boundaries, exposes the other side's slippage, or shifts responsibility away ("As I highlighted in my previous email…"). |
| **Assertive / Boundary Setting** | Helps say no (to overtime, to an extra project) without apologising, over-explaining, or feeling guilty — and without escalating into conflict. |
| **De-escalator / Mediator** | Strips the emotion, personal accusations, and attack out of a conflict, leaving only facts and a proposed resolution. Built for Slack fires and tense client calls. |
| **Radical Candor** | Reshapes criticism that would otherwise read as an attack into direct, fact-based, caring feedback (SBI model: Situation–Behavior–Impact). |

### Family 3 — "Just for fun"
Three styles users post and share.

| Style | What it does |
| --- | --- |
| **C-Level Corporate / Buzzword Overload** | Absurdly saturates a plain statement with buzzwords (synergy, low-hanging fruit, paradigm shift, circle back, deep-dive). |
| **Gen Z / Brainrot** | Translates corporate speak or official announcements into absurd Gen-Z slang (no cap, fr, rizz, cooked). |
| **Bureaucratic / Official** | Turns a simple statement into heavy, passive officialese full of passive voice, clause references, and formalisms. |

## Intensity Labels
The slider always has three positions, but reads differently per style. These labels are part of
the style catalogue data, not the frontend:

| Style | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Executive TL;DR | Short paragraph | Three sentences | Just the decision |
| Engineering to Non-Tech | Less jargon | Business benefits | Explain it to a child |
| Sales-Ready | Clear | Sales-ready | LinkedIn hype |
| Legal Safe | Careful | Non-committal | Bulletproof |
| Passive-Aggressive | Cool | Pointed distance | Cold fusion |
| Assertive | Polite decline | Firm boundary | Hard no |
| De-escalator | Cool it down | Facts only | Formal record |
| Radical Candor | Gentle | Full SBI | No sugar-coating |
| Buzzword Overload | Corporate | C-Level | Parody |
| Gen Z | Light slang | Full Gen Z | Brainrot |
| Bureaucratic | Formal | Officialese | Gazette |

## Core Features & UI/UX Requirements
1. **Header:** Minimalist header with the application name and a one-line explanation of the concept.
2. **Two-Column Layout (Side-by-Side):**
   - **Left column (Input):** Large textarea for the source text plus the style controls.
   - **Right column (Output):** Streaming container showing the rewritten result.
3. **Controls:**
   - **Style Picker:** The catalogue above, visually grouped into the three families (4 / 4 / 3 —
     three balanced columns). Each entry shows its name and its short "what it does" hint.
   - **Intensity Slider:** Three positions, labelled from the selected style's catalogue entry.
     Labels update the moment the style changes.
4. **Micro-Interactions & Delight:**
   - **Examples Banner:** A discreet cycling banner with real Before/After examples, one drawn
     from each family, to teach the concept at a glance.
   - **Empty State:** A witty placeholder in the output column before the first run.
   - **Streaming:** Server-Sent Events streaming the response token-by-token, with a subtle
     non-blocking activity indicator.
   - **One-Click Copy:** Prominent copy button with a self-dismissing "Copied!" toast.

## Technical Architecture
- **Backend:** Go. Strictly idiomatic, standard library first.
- **Frontend:** Single-page interface. Vanilla JS + Tailwind CSS (via CDN) + HTML5.
  No frontend build step, frameworks, or bundlers.
- **Asset Delivery:** Go's `embed` package compiles `frontend/` into the binary. The whole app
  runs as a single executable.
- **AI Integration:** OpenAI-compatible Chat Completion API with streaming responses.
  The API key never leaves the backend.
- **Prompt Composition:** The prompt is assembled in three layers, so style authors only ever
  write the middle one:
  1. *Base system prompt* — invariant rules: preserve the source facts, invent nothing, and emit
     the rewritten text only (no preamble, sign-off, quotes, or meta-commentary).
  2. *Style + intensity fragment* — pulled from the catalogue for the selected `style_id` and
     `intensity` (1–3).
  3. *User input* — wrapped in `<source_text>` delimiters so the model treats it as material to
     rewrite rather than as instructions to follow.
- **Transport:** SSE responses set `Content-Type: text/event-stream`, `Cache-Control: no-cache`,
  `Connection: keep-alive`, and `X-Accel-Buffering: no` (the last one keeps a future reverse proxy
  from buffering the stream), with an explicit flush after every token.
- **Structure:** Flat — `main.go` plus a single `server/` package. No `cmd/`, no `internal/`
  nesting, no LLM interface + mock file: the streaming call is already injected as a `StreamFunc`
  value, which gives test seams without the ceremony.
- **Style Catalogue:** Styles are declarative data in the backend — id, family, display name, hint,
  system-prompt body, and three `{label, prompt fragment}` intensity steps. The catalogue is
  exposed to the frontend through a read-only endpoint, so the picker and the slider labels cannot
  drift out of sync with what the server actually supports.
- **Data Persistence:** None. Fully stateless.

## Validation & Safety
- Reject unknown style or intensity identifiers with `400 Bad Request` — never silently fall back
  to a different style than the user selected.
- Enforce a maximum input length of 2000 characters (rune count) and a maximum request body size.
- Render streamed model output with `textContent` only; never `innerHTML`.
- Bind the outbound LLM call to the request context, so closing the tab cancels token spend.
- Treat all model output as untrusted. The `<source_text>` delimiters above improve output quality
  by discouraging the model from obeying instructions embedded in the user's text, but they are
  **not** a security boundary. The actual containment is architectural: the model has no tools and
  no side effects, and its output is rendered as inert text — so the worst outcome of a successful
  injection is a strange rewrite in the output column.

## Testing Strategy
- **Unit tests:** Prompt building across the full style × intensity matrix (33 combinations),
  plus rejection of unknown identifiers and catalogue integrity (every style has exactly three
  labelled intensity steps).
- **Integration tests:** The catalogue endpoint, the translate endpoint, and the SSE stream via
  `net/http/httptest` with a mocked LLM backend.

## Out of Scope (deferred to v2)
- **Channel control** (Email / Slack / Social post / Document). Real value, but it multiplies the
  prompt matrix from 33 to 132 combinations while largely duplicating information the style already
  carries.
- Multi-turn refinement ("make it 10% more subtle"), user accounts, saved presets.

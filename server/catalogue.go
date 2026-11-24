package server

import (
	"errors"
	"slices"
)

// Errors returned when a request names something the catalogue does not offer.
// The handler maps both to 400 Bad Request: silently substituting a different
// style would hand the user text written in a voice they did not choose.
var (
	ErrUnknownStyle     = errors.New("unknown style")
	ErrInvalidIntensity = errors.New("intensity must be 1, 2, or 3")
)

// IntensitySteps is the number of positions on the intensity slider. Every
// style defines exactly this many, which CatalogueIsValid enforces.
const IntensitySteps = 3

// Family groups styles into one of the three columns of the style picker.
type Family struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Blurb string `json:"blurb"`
}

// Intensity is one position of a style's slider. Label is what the user reads;
// Guidance is the prompt fragment appended to the style's own instructions.
//
// Labels are per style on purpose: "maximum" means nothing on its own, whereas
// "No sugar-coating" or "Brainrot" tells the user exactly what they are asking
// for.
type Intensity struct {
	Label    string `json:"label"`
	Guidance string `json:"-"`
}

// Style is one communication archetype. Guidance fields stay server-side —
// the frontend only needs to draw the picker, not to know how the model is
// steered.
type Style struct {
	ID       string                    `json:"id"`
	Family   string                    `json:"family"`
	Name     string                    `json:"name"`
	Hint     string                    `json:"hint"`
	Guidance string                    `json:"-"`
	Steps    [IntensitySteps]Intensity `json:"intensity"`
}

// Families are rendered in this order, left to right.
var families = []Family{
	{
		ID:    "practical",
		Name:  "Translate for your audience",
		Blurb: "Render what you wrote for someone who is not you.",
	},
	{
		ID:    "conflict",
		Name:  "Difficult conversations",
		Blurb: "Dodge it coldly, hold your ground, defuse it, or say the hard thing kindly.",
	},
	{
		ID:    "fun",
		Name:  "Just for fun",
		Blurb: "The ones you paste into the group chat.",
	},
}

// styles is the catalogue, ordered as the picker displays it.
var styles = []Style{
	// --- Family: practical ------------------------------------------------
	{
		ID:     "executive-tldr",
		Family: "practical",
		Name:   "Executive TL;DR",
		Hint:   "Five rambling paragraphs into the takeaway and a recommended decision.",
		Guidance: `Rewrite as a briefing for a busy executive. Lead with the conclusion, not the
chronology. Keep only what changes a decision: the situation, the impact, and what you
recommend. Cut background, hedging, and anything the reader already knows. Never invent a
recommendation the source does not support — if the source asks a question rather than
proposing an answer, surface the question as the decision to be made.`,
		Steps: [IntensitySteps]Intensity{
			{"Short paragraph", "Compress to one tight paragraph that still carries the supporting reasoning."},
			{"Three sentences", "Compress to at most three sentences: situation, impact, recommendation."},
			{"Just the decision", "Compress to a single sentence naming the decision needed. Add nothing else."},
		},
	},
	{
		ID:     "eli5",
		Family: "practical",
		Name:   "Engineering to Non-Tech",
		Hint:   "Jargon, bug reports, and architecture turned into plain business language.",
		Guidance: `Rewrite technical content for an intelligent reader with no engineering background —
a client, a marketing colleague, an executive. Replace jargon with plain words or a concrete
analogy. Frame everything in terms of what it means for them: what works, what does not, what
it costs, when it lands. Preserve every fact and number exactly; simplifying the language must
never simplify the truth.`,
		Steps: [IntensitySteps]Intensity{
			{"Less jargon", "Keep the structure but replace jargon with plain equivalents, defining any term that must stay."},
			{"Business benefits", "Reframe entirely around impact and outcomes. Lead with what it means for the reader, not how it works."},
			{"Explain it to a child", "Use only everyday words and one vivid analogy. Assume zero domain knowledge."},
		},
	},
	{
		ID:     "sales-ready",
		Family: "practical",
		Name:   "Sales-Ready",
		Hint:   "A raw feature spec turned into something people actually want to read.",
		Guidance: `Rewrite a dry description into persuasive copy. Lead with the benefit, keep sentences
short and confident, and end with a clear reason to act. Stay strictly within what the source
claims: no invented metrics, customers, awards, or capabilities. Enthusiasm comes from framing,
never from fabrication.`,
		Steps: [IntensitySteps]Intensity{
			{"Clear", "Keep it factual and readable. Sell through clarity and a confident tone, not adjectives."},
			{"Sales-ready", "Add persuasive framing, benefit-led phrasing, and a closing call to action."},
			{"LinkedIn hype", "Go full social-post energy: punchy fragments, line breaks for rhythm, an opening hook. Stop short of parody."},
		},
	},
	{
		ID:     "legal-safe",
		Family: "practical",
		Name:   "Legal Safe",
		Hint:   "Loose promises turned into language that commits you to nothing.",
		Guidance: `Rewrite so the text commits the author to as little as possible while still being
useful and honest. Convert firm promises into qualified statements ("to the best of our current
knowledge", "at this time", "subject to"). Attach conditions to every timeline. Replace
guarantees with intentions. Keep it professional and readable — this is careful phrasing, not
a wall of disclaimers, and it must never deny a fact the source states.`,
		Steps: [IntensitySteps]Intensity{
			{"Careful", "Soften absolute promises into intentions and add light qualifiers where the source over-commits."},
			{"Non-committal", "Qualify every commitment, date, and outcome. State nothing as certain."},
			{"Bulletproof", "Assume the text will be read back in a dispute. Condition everything and commit to nothing beyond present intent."},
		},
	},

	// --- Family: conflict --------------------------------------------------
	{
		ID:     "passive-aggressive",
		Family: "conflict",
		Name:   "Passive-Aggressive",
		Hint:   "Impeccably polite on the surface. Not on the inside.",
		Guidance: `Rewrite so the surface is flawlessly courteous while the subtext makes the author's
position unmistakable. Use the classic devices: the documented reminder ("as I mentioned in my
email of the 14th"), the visible paper trail, the helpfully quoted process, the responsibility
returned to the sender ("happy to proceed once X is confirmed on your side"). Never insult and
never say anything overtly hostile — every sentence must survive being forwarded to HR while
still landing.`,
		Steps: [IntensitySteps]Intensity{
			{"Cool", "Drop the warmth. Stay correct and professional, with a hint of distance."},
			{"Pointed distance", "Add one documented reminder and hand responsibility back to the recipient."},
			{"Cold fusion", "Maximum politeness, maximum subtext. Reference prior messages, cc the process, and close every escape route — without one impolite word."},
		},
	},
	{
		ID:     "assertive",
		Family: "conflict",
		Name:   "Assertive",
		Hint:   "Say no without apologising, over-explaining, or picking a fight.",
		Guidance: `Rewrite as a clear boundary. State the position once, plainly, in the first sentence.
Remove apologies, guilt, and the pile of justifications people add when they feel they need
permission — one honest reason is enough, and no reason is often better. Stay warm and
non-hostile: this declines a request, it does not attack the person. Where the source allows,
offer a concrete alternative.`,
		Steps: [IntensitySteps]Intensity{
			{"Polite decline", "Decline clearly but softly, with a brief reason and an alternative if one exists."},
			{"Firm boundary", "State the boundary in one sentence. Keep exactly one reason and drop every apology."},
			{"Hard no", "A flat, courteous refusal. No reasons, no apologies, no negotiating room."},
		},
	},
	{
		ID:     "de-escalator",
		Family: "conflict",
		Name:   "De-escalator",
		Hint:   "Takes the heat out of a thread and leaves the facts standing.",
		Guidance: `Rewrite to lower the temperature. Strip accusations, sarcasm, blame, and every
sentence that starts with "you always" or "you never". Keep the verifiable facts, acknowledge
the other side's position where the source allows it, and end with a concrete proposal or
question that moves toward resolution. Never concede fault the source does not concede.`,
		Steps: [IntensitySteps]Intensity{
			{"Cool it down", "Remove the heat and sarcasm but keep the author's voice and the substance of the complaint."},
			{"Facts only", "Strip all emotional content. Leave a neutral account of what happened and a proposed next step."},
			{"Formal record", "Neutral, minimal, and unarguable. Written as if both sides will reread it in a month."},
		},
	},
	{
		ID:     "radical-candor",
		Family: "conflict",
		Name:   "Radical Candor",
		Hint:   "Criticism reshaped into feedback that lands instead of wounding.",
		Guidance: `Rewrite the criticism using the SBI model: the specific Situation, the observable
Behavior, and the concrete Impact it had. Judge the work, never the person — no character
claims, no "you're careless". Be direct about the problem while making it clear the point is
improvement, and close with a clear expectation or an offer of support.`,
		Steps: [IntensitySteps]Intensity{
			{"Gentle", "Open by acknowledging what went well, then deliver the SBI feedback warmly."},
			{"Full SBI", "Clean Situation-Behavior-Impact with no cushioning, closing with a clear expectation."},
			{"No sugar-coating", "Say the hard thing in the first sentence. Direct and unsoftened, but strictly about the work."},
		},
	},

	// --- Family: fun -------------------------------------------------------
	{
		ID:     "buzzword",
		Family: "fun",
		Name:   "Buzzword Overload",
		Hint:   "Synergy. Low-hanging fruit. Let's circle back and deep-dive on that.",
		Guidance: `Rewrite as management-speak. Reach for synergy, alignment, low-hanging fruit,
paradigm shift, circle back, deep-dive, bandwidth, north star, and every stakeholder who might
conceivably be looped in. The original meaning must survive underneath, however deeply buried —
the joke only works if the reader can still tell what was actually said.`,
		Steps: [IntensitySteps]Intensity{
			{"Corporate", "Ordinary business register. A few buzzwords, nothing anyone would blink at."},
			{"C-Level", "Dense strategy-deck language. Every plain word swapped for its corporate equivalent."},
			{"Parody", "Buzzword saturation. Absurd, self-important, and barely holding on to the original point."},
		},
	},
	{
		ID:     "gen-z",
		Family: "fun",
		Name:   "Gen Z",
		Hint:   "Corporate announcement, translated for the group chat.",
		Guidance: `Rewrite in Gen-Z internet register: lowercase, slang, and the current vocabulary
(no cap, fr, lowkey, rizz, cooked, it's giving, ate). Keep the underlying message recoverable —
the humour comes from the collision between the register and the content, so if the meaning is
lost the joke is too. Keep it playful; no slurs and nothing genuinely offensive.`,
		Steps: [IntensitySteps]Intensity{
			{"Light slang", "Casual and lowercase with a few slang terms. Still perfectly understandable."},
			{"Full Gen Z", "Committed slang and internet cadence throughout."},
			{"Brainrot", "Maximum unhinged. Stacked slang, no punctuation discipline, pure group-chat energy."},
		},
	},
	{
		ID:     "bureaucratic",
		Family: "fun",
		Name:   "Bureaucratic",
		Hint:   "A simple sentence, rendered as official correspondence.",
		Guidance: `Rewrite as heavy officialese. Prefer the passive voice, nominalisations, and long
subordinate clauses. Refer to the author in the third person, cite paragraphs and procedures,
and let no simple verb survive where a noun phrase will do. Any procedure numbers you invent
must be obviously generic — the effect is bureaucratic weight, not a forged document.`,
		Steps: [IntensitySteps]Intensity{
			{"Formal", "Official written register. Passive voice and formal vocabulary, still easy to follow."},
			{"Officialese", "Full administrative style with clause references and third-person self-reference."},
			{"Gazette", "Impenetrable. Nested clauses, procedure citations, and no trace of a human being."},
		},
	},
}

// Families returns the display order of the picker's three columns.
func Families() []Family {
	return families
}

// Styles returns the catalogue in display order.
func Styles() []Style {
	return slices.Clone(styles)
}

// LookupStyle finds a style by its identifier.
func LookupStyle(id string) (Style, bool) {
	for _, style := range styles {
		if style.ID == id {
			return style, true
		}
	}
	return Style{}, false
}

'use strict';

/**
 * Style & Intent Translator — frontend controller.
 *
 * Responsibilities:
 *  - load the style catalogue from GET /api/styles and build the picker from
 *    it, so the UI can never offer a style the backend would reject;
 *  - keep the intensity slider labelled in the selected style's own terms;
 *  - rotate the Before/After examples banner;
 *  - POST the request and consume the Server-Sent Events stream with a fetch
 *    reader, appending tokens via `textContent` only (never `innerHTML`) so any
 *    markup the model emits is rendered as inert text — this blocks XSS;
 *  - surface errors gracefully inside the output container;
 *  - copy the result to the clipboard with a toast confirmation;
 *  - lock the controls while a translation is in flight.
 */
(() => {
  // --- Constants ------------------------------------------------------------

  const BANNER_EXAMPLES = [
    {
      style: 'Executive TL;DR',
      before:
        'So basically we looked at three vendors and after a lot of back and forth…',
      after: 'Recommending Vendor B. Same price, ships six weeks sooner.',
    },
    {
      style: 'Assertive',
      before:
        'Sorry, I know it’s a lot to ask but I really don’t think I can maybe do this?',
      after: 'I can’t take this on this sprint. I can pick it up after the 12th.',
    },
    {
      style: 'Engineering to Non-Tech',
      before: 'The N+1 in the ORM layer is blowing up p99 latency under load.',
      after:
        'The page slows to a crawl at peak hours because we ask the database the same question hundreds of times.',
    },
    {
      style: 'Passive-Aggressive',
      before: 'You ignored my last three messages about this.',
      after:
        'Following up on my notes from the 3rd, the 9th, and the 14th — happy to resend if helpful.',
    },
    {
      style: 'Gen Z',
      before:
        'Please be advised that the deployment window has been rescheduled.',
      after: 'deploy got moved bestie, we are so not shipping today fr',
    },
  ];

  const TOAST_DURATION_MS = 2200;
  const BANNER_INTERVAL_MS = 5000;

  const STYLE_BUTTON_CLASS =
    'style-btn rounded-lg border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-600 transition hover:border-indigo-300 aria-pressed:border-indigo-600 aria-pressed:bg-indigo-600 aria-pressed:text-white disabled:cursor-not-allowed disabled:opacity-50';

  // --- Element references ---------------------------------------------------

  const inputEl = document.getElementById('input');
  const charCountEl = document.getElementById('char-count');
  const pickerEl = document.getElementById('style-picker');
  const styleHintEl = document.getElementById('style-hint');
  const intensityEl = document.getElementById('intensity');
  const intensityLabelEl = document.getElementById('intensity-label');
  const intensityScaleEl = document.getElementById('intensity-scale');
  const translateBtn = document.getElementById('translate-btn');
  const btnLabelEl = document.getElementById('btn-label');
  const btnSpinnerEl = document.getElementById('btn-spinner');
  const statusEl = document.getElementById('status');
  const outputEl = document.getElementById('output');
  const copyBtn = document.getElementById('copy-btn');
  const bannerStyleEl = document.getElementById('banner-style');
  const bannerTextEl = document.getElementById('banner-text');
  const toastEl = document.getElementById('toast');

  // --- State ----------------------------------------------------------------

  let catalogue = { families: [], styles: [] };
  let styleButtons = [];
  let selectedStyle = null;
  let isGenerating = false;
  let lastResult = '';
  let bannerIndex = 0;
  let toastTimer = 0;

  // --- Examples banner -------------------------------------------------

  function renderBanner() {
    const example = BANNER_EXAMPLES[bannerIndex];

    bannerStyleEl.textContent = example.style;

    const before = document.createElement('span');
    before.className = 'text-slate-400 line-through decoration-slate-300';
    before.textContent = example.before;

    const arrow = document.createElement('span');
    arrow.className = 'mx-2 font-semibold text-indigo-400';
    arrow.textContent = '→';

    const after = document.createElement('span');
    after.className = 'font-medium text-slate-700';
    after.textContent = example.after;

    bannerTextEl.replaceChildren(before, arrow, after);

    // Restart the fade animation on every rotation.
    bannerTextEl.classList.remove('fade-in');
    void bannerTextEl.offsetWidth;
    bannerTextEl.classList.add('fade-in');

    bannerIndex = (bannerIndex + 1) % BANNER_EXAMPLES.length;
  }

  // --- Style catalogue ------------------------------------------------------

  /**
   * Builds the picker: one labelled group per family, in the order the backend
   * returned them. Every element is created with textContent, so catalogue
   * copy is inserted as text and never parsed as markup.
   */
  function renderPicker() {
    styleButtons = [];
    const groups = catalogue.families.map((family) => {
      const group = document.createElement('div');

      const heading = document.createElement('p');
      heading.className =
        'text-[11px] font-semibold uppercase tracking-wider text-slate-400';
      heading.textContent = family.name;

      const row = document.createElement('div');
      row.className = 'mt-1.5 flex flex-wrap gap-1.5';

      catalogue.styles
        .filter((style) => style.family === family.id)
        .forEach((style) => {
          const button = document.createElement('button');
          button.type = 'button';
          button.className = STYLE_BUTTON_CLASS;
          button.textContent = style.name;
          button.title = style.hint;
          button.setAttribute('aria-pressed', 'false');
          button.addEventListener('click', () => selectStyle(style));
          styleButtons.push({ button, style });
          row.append(button);
        });

      group.append(heading, row);
      return group;
    });

    pickerEl.replaceChildren(...groups);
  }

  function selectStyle(style) {
    selectedStyle = style;
    styleButtons.forEach((entry) => {
      entry.button.setAttribute(
        'aria-pressed',
        String(entry.style.id === style.id)
      );
    });
    styleHintEl.textContent = style.hint;
    renderIntensity();
  }

  /** Relabels the slider for the selected style and reflects its position. */
  function renderIntensity() {
    if (selectedStyle === null) {
      return;
    }
    const steps = selectedStyle.intensity;
    const current = steps[Number(intensityEl.value) - 1];

    intensityLabelEl.textContent = current ? current.label : '';

    const scaleSpans = Array.from(intensityScaleEl.children);
    scaleSpans.forEach((span, i) => {
      span.textContent = steps[i] ? steps[i].label : '';
    });
  }

  async function loadCatalogue() {
    const response = await fetch('/api/styles');
    if (!response.ok) {
      throw new Error(`Could not load the style catalogue (HTTP ${response.status}).`);
    }
    const payload = await response.json();
    if (!Array.isArray(payload.styles) || payload.styles.length === 0) {
      throw new Error('The style catalogue came back empty.');
    }
    catalogue = { families: payload.families ?? [], styles: payload.styles };

    renderPicker();
    selectStyle(catalogue.styles[0]);
    intensityEl.disabled = false;
    refreshInputState();
  }

  /** Renders a catalogue-loading failure into the picker area. */
  function showCatalogueError(message) {
    const box = document.createElement('p');
    box.className =
      'rounded-lg border border-red-200 bg-red-50 p-3 text-xs text-red-700';
    box.textContent = `${message} Reload the page to try again.`;
    pickerEl.replaceChildren(box);
    styleHintEl.textContent = '';
    intensityEl.disabled = true;
    translateBtn.disabled = true;
  }

  // --- Input controls -------------------------------------------------------

  function refreshInputState() {
    charCountEl.textContent = String(inputEl.value.length);
    if (!isGenerating) {
      translateBtn.disabled = inputEl.value.trim() === '' || selectedStyle === null;
    }
  }

  // --- Output rendering -----------------------------------------------------

  // startResult clears the output container (removing the empty state) and
  // returns a fresh paragraph element to stream tokens into.
  function startResult() {
    const paragraph = document.createElement('p');
    paragraph.className =
      'caret whitespace-pre-wrap break-words text-sm leading-relaxed text-slate-800';
    outputEl.replaceChildren(paragraph);
    return paragraph;
  }

  function finishResult(paragraph) {
    paragraph.classList.remove('caret');
    lastResult = paragraph.textContent;
    copyBtn.disabled = lastResult === '';
  }

  // showOutputError renders a failure message inside the output container.
  // The message may echo server text, so it is set via textContent.
  function showOutputError(message) {
    const box = document.createElement('div');
    box.className =
      'rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700';

    const title = document.createElement('p');
    title.className = 'font-semibold';
    title.textContent = 'Translation failed';

    const detail = document.createElement('p');
    detail.className = 'mt-1 text-red-600';
    detail.textContent = message;

    box.append(title, detail);
    outputEl.replaceChildren(box);

    lastResult = '';
    copyBtn.disabled = true;
  }

  // --- Generation lifecycle -------------------------------------------------

  function setGenerating(on) {
    isGenerating = on;

    translateBtn.disabled = on || inputEl.value.trim() === '';
    btnLabelEl.textContent = on ? 'Translating…' : 'Translate';
    btnSpinnerEl.classList.toggle('hidden', !on);

    statusEl.classList.toggle('hidden', !on);
    statusEl.classList.toggle('inline-flex', on);

    // Lock the rest of the controls while a translation is in flight.
    inputEl.disabled = on;
    intensityEl.disabled = on;
    styleButtons.forEach((entry) => {
      entry.button.disabled = on;
    });
    if (on) {
      copyBtn.disabled = true;
    }
  }

  /**
   * Consumes the Server-Sent Events stream line by line. Each `data:` line
   * carries a JSON payload shaped {token?, done?, error?}. Tokens are appended
   * with textContent so they can never be parsed as HTML.
   *
   * Throws an Error if the stream delivers an error event or ends without a done event.
   */
  async function consumeStream(body, resultEl) {
    const reader = body.getReader();
    const decoder = new TextDecoder();
    let buffer = '';
    let streamError = null;
    let sawDone = false;

    const handleLine = (line) => {
      if (!line.startsWith('data:')) {
        return; // blank separator lines and SSE comments are ignored
      }
      const payload = line.slice(5).trim();
      if (payload === '') {
        return;
      }

      let event;
      try {
        event = JSON.parse(payload);
      } catch {
        return; // skip malformed frames defensively
      }

      if (typeof event.error === 'string' && event.error !== '') {
        streamError = event.error;
      } else if (typeof event.token === 'string') {
        resultEl.textContent += event.token; // XSS-safe: text node, never HTML
      }
      if (event.done === true) {
        sawDone = true;
      }
    };

    for (;;) {
      const { done, value } = await reader.read();
      if (done) {
        break;
      }
      buffer += decoder.decode(value, { stream: true });

      const lines = buffer.split('\n');
      buffer = lines.pop() ?? ''; // keep the trailing partial line buffered
      lines.forEach(handleLine);
    }

    buffer += decoder.decode(); // flush any bytes pending in the decoder
    if (buffer !== '') {
      handleLine(buffer);
    }

    if (streamError !== null) {
      throw new Error(streamError);
    }
    // A stream that closes without the done event was cut short (dropped
    // connection, proxy timeout); never present a partial rewrite as complete.
    if (!sawDone) {
      throw new Error('The connection ended before the rewrite was complete.');
    }
  }

  async function translate() {
    if (isGenerating) {
      return;
    }
    if (selectedStyle === null) {
      showOutputError('The style catalogue has not loaded yet.');
      return;
    }
    const text = inputEl.value.trim();
    if (text === '') {
      showOutputError('Type something first — the translator needs raw material.');
      return;
    }

    setGenerating(true);
    const resultEl = startResult();

    try {
      const response = await fetch('/api/translate', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          text,
          style: selectedStyle.id,
          intensity: Number(intensityEl.value),
        }),
      });

      if (!response.ok) {
        const serverMessage = (await response.text()).trim();
        throw new Error(
          serverMessage || `Request failed (HTTP ${response.status}).`
        );
      }
      if (!response.body) {
        throw new Error('Streaming is not supported by this browser.');
      }

      await consumeStream(response.body, resultEl);

      if (resultEl.textContent === '') {
        throw new Error('The translator returned an empty response. Please try again.');
      }
      finishResult(resultEl);
    } catch (error) {
      showOutputError(
        error instanceof Error ? error.message : 'An unexpected error occurred.'
      );
    } finally {
      setGenerating(false);
    }
  }

  // --- Copy to clipboard ----------------------------------------------------

  function showToast(message) {
    toastEl.textContent = message;
    toastEl.classList.remove('opacity-0', 'translate-y-4');
    toastEl.classList.add('opacity-100', 'translate-y-0');

    window.clearTimeout(toastTimer);
    toastTimer = window.setTimeout(() => {
      toastEl.classList.add('opacity-0', 'translate-y-4');
      toastEl.classList.remove('opacity-100', 'translate-y-0');
    }, TOAST_DURATION_MS);
  }

  async function copyResult() {
    if (lastResult === '') {
      return;
    }
    try {
      await navigator.clipboard.writeText(lastResult);
      showToast('Copied to clipboard ✓');
    } catch {
      showToast('Copy failed — please select and copy manually.');
    }
  }

  // --- Event wiring ---------------------------------------------------------

  inputEl.addEventListener('input', refreshInputState);

  inputEl.addEventListener('keydown', (event) => {
    if ((event.metaKey || event.ctrlKey) && event.key === 'Enter') {
      event.preventDefault();
      if (!translateBtn.disabled) {
        translate();
      }
    }
  });

  intensityEl.addEventListener('input', renderIntensity);

  translateBtn.addEventListener('click', translate);
  copyBtn.addEventListener('click', copyResult);

  // --- Init -----------------------------------------------------------------

  refreshInputState();
  renderBanner();
  window.setInterval(renderBanner, BANNER_INTERVAL_MS);

  loadCatalogue().catch((error) => {
    showCatalogueError(
      error instanceof Error ? error.message : 'Could not load the style catalogue.'
    );
  });
})();

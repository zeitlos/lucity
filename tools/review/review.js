const MAX_LINK_PROMPT = 13000;

const css = `
:host { all: initial; }
* { box-sizing: border-box; font: 13px/1.45 ui-sans-serif, system-ui, -apple-system, sans-serif; }
.layer { position: fixed; inset: 0; pointer-events: none; z-index: 2147483646; }
.outline { position: fixed; border: 2px solid #7c3aed; background: rgb(124 58 237 / 0.08); border-radius: 3px; display: none; }
.pin { position: fixed; pointer-events: auto; min-width: 20px; height: 20px; padding: 0 6px; border-radius: 10px; border: 0; background: #7c3aed; color: #fff; font-weight: 600; font-size: 11px; cursor: pointer; box-shadow: 0 2px 6px rgb(0 0 0 / 0.25); }
.bubble { position: fixed; pointer-events: auto; display: none; border: 0; border-radius: 6px; padding: 5px 10px; background: #1c1917; color: #fff; font-weight: 600; cursor: pointer; box-shadow: 0 4px 12px rgb(0 0 0 / 0.3); }
.bar { position: fixed; right: 16px; bottom: 16px; display: flex; gap: 6px; align-items: center; pointer-events: auto; }
.bar button, .panel button, .composer button { display: inline-flex; align-items: center; gap: 7px; border: 1px solid var(--line); background: var(--bg); color: var(--fg); border-radius: 8px; padding: 6px 11px; cursor: pointer; font-weight: 600; }
.bar button.on { background: #7c3aed; border-color: #7c3aed; color: #fff; }
kbd { font: 11px/1 ui-monospace, SFMono-Regular, Menlo, monospace; padding: 3px 5px; border-radius: 4px; border: 1px solid currentColor; opacity: 0.6; }
.badge { min-width: 18px; padding: 1px 5px; border-radius: 9px; background: #7c3aed; color: #fff; font-size: 11px; text-align: center; }
.panel header > div { font-weight: 700; font-size: 14px; }
.panel header .summary { display: block; color: var(--muted); font-weight: 400; font-size: 12px; }
.bar button.primary, .panel button.primary, .composer button.primary { background: var(--fg); color: var(--bg); border-color: var(--fg); }
.toast { color: var(--fg); background: var(--bg); border: 1px solid var(--line); border-radius: 8px; padding: 6px 10px; display: none; max-width: 320px; }
.card { pointer-events: auto; position: fixed; background: var(--bg); color: var(--fg); border: 1px solid var(--line); border-radius: 12px; box-shadow: 0 12px 32px rgb(0 0 0 / 0.25); }
.composer { width: 340px; padding: 12px; display: none; }
.quote { color: var(--muted); border-left: 3px solid #7c3aed; padding-left: 8px; margin: 0 0 8px; max-height: 84px; overflow: auto; white-space: pre-wrap; }
textarea { width: 100%; min-height: 80px; resize: vertical; border: 1px solid var(--line); border-radius: 8px; padding: 8px; background: var(--field); color: var(--fg); }
.row { display: flex; gap: 6px; justify-content: flex-end; margin-top: 8px; }
.row .left { margin-right: auto; }
.panel { right: 16px; bottom: 60px; width: 380px; max-height: min(640px, calc(100vh - 90px)); display: none; flex-direction: column; }
.panel header { display: flex; justify-content: space-between; align-items: center; padding: 12px 14px; border-bottom: 1px solid var(--line); font-weight: 700; }
.list { overflow: auto; padding: 4px 14px; flex: 1; }
.page { margin: 12px 0 4px; font-weight: 700; word-break: break-all; }
.page a { color: inherit; }
.item { border-top: 1px solid var(--line); padding: 8px 0; display: grid; grid-template-columns: 22px 1fr; gap: 6px; }
.item .n { color: #7c3aed; font-weight: 700; }
.item .q { color: var(--muted); }
.item .t { white-space: pre-wrap; }
.item .meta { display: flex; gap: 8px; margin-top: 4px; }
.item .meta a { color: var(--muted); cursor: pointer; text-decoration: underline; }
.detached { color: #b45309; }
.empty { color: var(--muted); padding: 12px 0; }
.foot { border-top: 1px solid var(--line); padding: 12px 14px; }
.foot textarea { min-height: 52px; }
.hint { color: var(--muted); font-size: 12px; margin-top: 6px; }
.layer { --bg: #fff; --fg: #1c1917; --muted: #57534e; --line: #d6d3d1; --field: #fafaf9; }
@media (prefers-color-scheme: dark) { .layer { --bg: #1c1917; --fg: #f5f5f4; --muted: #a8a29e; --line: #44403c; --field: #0c0a09; } }
`;

function h(tag, props = {}, ...children) {
  const element = document.createElement(tag);
  for (const [key, value] of Object.entries(props)) {
    if (key.startsWith('on')) {
      element.addEventListener(key.slice(2), value);
    }
    else if (key === 'class') {
      element.className = value;
    }
    else {
      element.setAttribute(key, value);
    }
  }
  for (const child of children.flat()) {
    if (child !== null && child !== undefined && child !== false) {
      element.append(child);
    }
  }
  return element;
}

function collapse(text) {
  return text.replace(/\s+/g, ' ').trim();
}

function textIndex(root) {
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  const map = [];
  let text = '';
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    const value = node.nodeValue ?? '';
    for (let offset = 0; offset < value.length; offset++) {
      const space = /\s/.test(value[offset]);
      if (space && (text === '' || text.endsWith(' '))) {
        continue;
      }
      text += space ? ' ' : value[offset];
      map.push([node, offset]);
    }
  }
  return { text, map };
}

function usableId(id) {
  return /^[a-zA-Z][\w-]*$/.test(id) && !/\d/.test(id);
}

function selectorFor(element) {
  const parts = [];
  let node = element;
  while (node && node !== document.body && node !== document.documentElement) {
    if (node.id && usableId(node.id)) {
      parts.unshift(`#${CSS.escape(node.id)}`);
      return parts.join(' > ');
    }
    const tag = node.tagName.toLowerCase();
    const siblings = node.parentElement ? [...node.parentElement.children].filter(child => child.tagName === node.tagName) : [];
    parts.unshift(siblings.length > 1 ? `${tag}:nth-of-type(${siblings.indexOf(node) + 1})` : tag);
    node = node.parentElement;
  }
  parts.unshift('body');
  return parts.join(' > ');
}

function headingFor(element) {
  const headings = [...document.querySelectorAll('h1, h2, h3, h4')];
  let found = null;
  for (const heading of headings) {
    if (heading.getClientRects().length === 0) {
      continue;
    }
    if (heading === element || heading.contains(element) || heading.compareDocumentPosition(element) & Node.DOCUMENT_POSITION_FOLLOWING) {
      found = heading;
    }
  }
  return found ? collapse(found.textContent ?? '').slice(0, 120) : '';
}

function elementOf(node) {
  return node.nodeType === Node.ELEMENT_NODE ? node : node.parentElement;
}

function elementLabel(element) {
  const text = collapse(element.innerText || element.getAttribute('alt') || element.getAttribute('aria-label') || element.getAttribute('title') || '');
  return text ? text.slice(0, 300) : `<${element.tagName.toLowerCase()}>`;
}

function locate(comment) {
  let root = null;
  try {
    root = document.querySelector(comment.selector);
  }
  catch {
    root = null;
  }
  if (comment.kind === 'element') {
    return root ? { element: root } : null;
  }
  for (const scope of [root, document.body]) {
    if (!scope) {
      continue;
    }
    const { text, map } = textIndex(scope);
    let start = -1;
    const withContext = comment.before + comment.quote;
    if (comment.before && text.includes(withContext)) {
      start = text.indexOf(withContext) + comment.before.length;
    }
    else {
      start = text.indexOf(comment.quote);
    }
    if (start === -1 || !map[start] || !map[start + comment.quote.length - 1]) {
      continue;
    }
    const [startNode, startOffset] = map[start];
    const [endNode, endOffset] = map[start + comment.quote.length - 1];
    const range = document.createRange();
    range.setStart(startNode, startOffset);
    range.setEnd(endNode, endOffset + 1);
    return { range };
  }
  return null;
}

export function mountReview(options = {}) {
  if (window.__review) {
    return window.__review;
  }
  const project = options.project ?? document.title;
  const folder = options.folder ?? '';
  const source = options.source ?? (() => '');
  const key = `review:${location.origin}`;

  let state = load();
  let reviewing = false;
  let pending = null;
  let editing = null;
  let resolved = [];
  let path = location.pathname;

  const host = h('div', { 'data-review': '' });
  const shadow = host.attachShadow({ mode: 'open' });
  const outline = h('div', { class: 'outline' });
  const bubble = h('button', { class: 'bubble', onmousedown: event => event.preventDefault(), onclick: openPending }, 'Comment');
  const pins = h('div');
  const quote = h('p', { class: 'quote' });
  const field = h('textarea', { placeholder: 'What should change?', onkeydown: composerKeys });
  const remove = h('button', { class: 'left', onclick: deleteEditing }, 'Delete');
  const composer = h('div', { class: 'card composer' }, quote, field, h('div', { class: 'row' }, remove, h('button', { onclick: closeComposer }, 'Cancel', h('kbd', {}, 'Esc')), h('button', { class: 'primary', onclick: saveComposer }, 'Save', h('kbd', {}, '⌘↵'))));
  const list = h('div', { class: 'list' });
  const note = h('textarea', { placeholder: 'General note for the whole review (optional)', oninput: () => save({ note: note.value }) });
  const summary = h('span', { class: 'summary' });
  const panel = h('div', { class: 'card panel', onkeydown: panelKeys },
    h('header', {}, h('div', {}, 'Send review', summary), h('button', { onclick: () => togglePanel(false) }, 'Close', h('kbd', {}, 'Esc'))),
    list,
    h('div', { class: 'foot' }, note,
      h('div', { class: 'row' }, h('button', { class: 'left', onclick: clearAll }, 'Clear'), h('button', { onclick: copyReview }, 'Copy'), h('button', { class: 'primary', onclick: sendReview }, 'Send to Claude', h('kbd', {}, '⌘↵'))),
      h('div', { class: 'hint' }, 'Send to Claude opens a new Claude Code session with the review filled in, ready for you to send. Copy is for pasting into a session that is already running.')));
  const toast = h('div', { class: 'toast' });
  const modeLabel = h('span', {}, 'Review');
  const modeButton = h('button', { onclick: () => setReviewing(!reviewing), title: 'Select text, or hold ⌥ and click an element, to comment' }, modeLabel, h('kbd', {}, '⌥R'));
  const countBadge = h('span', { class: 'badge' });
  const sendButton = h('button', { class: 'primary', onclick: () => togglePanel(), title: 'Look over your comments and send them to Claude' }, 'Send review', countBadge, h('kbd', {}, '⌥S'));
  const bar = h('div', { class: 'bar' }, toast, modeButton, sendButton);
  const layer = h('div', { class: 'layer' }, outline, pins, bubble, composer, panel, bar);
  shadow.append(h('style', {}, css), layer);
  document.documentElement.append(host);

  const highlightStyle = h('style', { 'data-review': '' }, '::highlight(review) { background: rgb(124 58 237 / 0.22); }');
  document.head.append(highlightStyle);

  function load() {
    try {
      return { comments: [], note: '', ...JSON.parse(localStorage.getItem(key) ?? '{}') };
    }
    catch {
      return { comments: [], note: '' };
    }
  }

  function save(change) {
    state = { ...state, ...change };
    localStorage.setItem(key, JSON.stringify(state));
  }

  function pageComments(page = location.pathname) {
    return state.comments.filter(comment => comment.path === page);
  }

  function flash(message) {
    toast.textContent = message;
    toast.style.display = 'block';
    clearTimeout(flash.timer);
    flash.timer = setTimeout(() => {
      toast.style.display = 'none';
    }, 4000);
  }

  function setReviewing(value) {
    reviewing = value;
    modeButton.classList.toggle('on', reviewing);
    modeLabel.textContent = reviewing ? 'Reviewing' : 'Review';
    if (reviewing) {
      flash('Select text, or hold ⌥ and click an element, to comment.');
    }
    else {
      outline.style.display = 'none';
      bubble.style.display = 'none';
    }
  }

  function togglePanel(open = panel.style.display !== 'flex') {
    panel.style.display = open ? 'flex' : 'none';
    if (open) {
      closeComposer();
      renderPanel();
      panel.querySelector('button.primary')?.focus();
    }
  }

  function panelKeys(event) {
    if (event.key === 'Enter' && (event.metaKey || event.ctrlKey)) {
      event.preventDefault();
      sendReview();
    }
    if (event.key === 'Escape') {
      togglePanel(false);
    }
  }

  function place(element, rect, width, height) {
    const left = Math.min(Math.max(8, rect.left), window.innerWidth - width - 8);
    const below = rect.bottom + 8;
    const top = below + height > window.innerHeight - 8 ? Math.max(8, rect.top - height - 8) : below;
    element.style.left = `${left}px`;
    element.style.top = `${top}px`;
  }

  function anchorFromSelection(selection) {
    const range = selection.getRangeAt(0);
    const element = elementOf(range.commonAncestorContainer);
    const before = document.createRange();
    before.setStart(element, 0);
    before.setEnd(range.startContainer, range.startOffset);
    const after = document.createRange();
    after.setStart(range.endContainer, range.endOffset);
    after.setEnd(element, element.childNodes.length);
    return {
      kind: 'text',
      quote: collapse(range.toString()).slice(0, 300),
      before: collapse(before.toString()).slice(-30),
      after: collapse(after.toString()).slice(0, 30),
      selector: selectorFor(element),
      heading: headingFor(element),
      source: source(element) ?? '',
      rect: range.getBoundingClientRect(),
    };
  }

  function anchorFromElement(element) {
    return {
      kind: 'element',
      quote: elementLabel(element),
      before: '',
      after: '',
      selector: selectorFor(element),
      heading: headingFor(element),
      source: source(element) ?? '',
      rect: element.getBoundingClientRect(),
    };
  }

  function openComposer(anchor, comment = null) {
    pending = anchor;
    editing = comment;
    quote.textContent = (comment ?? anchor).kind === 'element' ? `Element: ${(comment ?? anchor).quote}` : (comment ?? anchor).quote;
    field.value = comment?.text ?? '';
    remove.style.display = comment ? '' : 'none';
    composer.style.display = 'block';
    bubble.style.display = 'none';
    place(composer, anchor?.rect ?? comment?.rect ?? { left: window.innerWidth / 2, top: 80, bottom: 80 }, 340, composer.offsetHeight || 220);
    field.focus();
  }

  function openPending() {
    if (pending) {
      openComposer(pending);
    }
  }

  function closeComposer() {
    composer.style.display = 'none';
    pending = null;
    editing = null;
  }

  function saveComposer() {
    const text = field.value.trim();
    if (!text) {
      field.focus();
      return;
    }
    if (editing) {
      save({ comments: state.comments.map(comment => comment.id === editing.id ? { ...comment, text } : comment) });
    }
    else if (pending) {
      const { rect, ...anchor } = pending;
      save({ comments: [...state.comments, { id: crypto.randomUUID(), path: location.pathname, title: document.title, ...anchor, text }] });
      window.getSelection()?.removeAllRanges();
      flash(`Saved. Click Send review when you're done.`);
    }
    closeComposer();
    render();
  }

  function deleteEditing() {
    if (editing) {
      save({ comments: state.comments.filter(comment => comment.id !== editing.id) });
    }
    closeComposer();
    render();
  }

  function composerKeys(event) {
    if (event.key === 'Enter' && (event.metaKey || event.ctrlKey)) {
      event.preventDefault();
      saveComposer();
    }
    if (event.key === 'Escape') {
      closeComposer();
    }
  }

  function resolve() {
    resolved = pageComments().map(comment => ({ comment, target: locate(comment) }));
    if (window.CSS?.highlights && window.Highlight) {
      const ranges = resolved.map(entry => entry.target?.range).filter(Boolean);
      CSS.highlights.set('review', new Highlight(...ranges));
    }
  }

  function layout() {
    pins.replaceChildren(...resolved.flatMap(({ comment, target }, index) => {
      if (!target) {
        return [];
      }
      const rects = target.range ? [...target.range.getClientRects()] : [target.element.getBoundingClientRect()];
      const rect = rects.at(-1);
      if (!rect || rect.bottom < 0 || rect.top > window.innerHeight) {
        return [];
      }
      const pin = h('button', { class: 'pin', title: comment.text, onclick: () => openComposer({ rect }, comment) }, String(index + 1));
      pin.style.left = `${Math.min(rect.right + 4, window.innerWidth - 28)}px`;
      pin.style.top = `${rect.top - 10}px`;
      return [pin];
    }));
  }

  function plural(count, word) {
    return `${count} ${word}${count === 1 ? '' : 's'}`;
  }

  function renderCount() {
    const count = state.comments.length;
    const pages = new Set(state.comments.map(comment => comment.path)).size;
    countBadge.textContent = String(count);
    sendButton.style.display = count > 0 ? '' : 'none';
    summary.textContent = count > 0 ? `${plural(count, 'comment')} on ${plural(pages, 'page')}` : 'No comments yet';
  }

  function renderPanel() {
    note.value = state.note ?? '';
    const pages = [...new Set(state.comments.map(comment => comment.path))];
    if (pages.length === 0) {
      list.replaceChildren(h('div', { class: 'empty' }, 'No comments yet. Turn on Review, then select text, or hold ⌥ and click an element.'));
      return;
    }
    const detached = new Set(resolved.filter(entry => !entry.target).map(entry => entry.comment.id));
    list.replaceChildren(...pages.flatMap(page => [
      h('div', { class: 'page' }, h('a', { href: page }, page)),
      ...pageComments(page).map((comment, index) => h('div', { class: 'item' },
        h('span', { class: 'n' }, String(index + 1)),
        h('div', {},
          h('div', { class: 'q' }, comment.kind === 'element' ? `Element: ${comment.quote}` : `“${comment.quote}”`),
          h('div', { class: 't' }, comment.text),
          h('div', { class: 'meta' },
            detached.has(comment.id) ? h('span', { class: 'detached' }, 'Not found on the page any more') : null,
            page === location.pathname ? h('a', { onclick: () => openComposer(null, comment) }, 'Edit') : null,
            h('a', { onclick: () => { save({ comments: state.comments.filter(entry => entry.id !== comment.id) }); render(); } }, 'Delete'))))),
    ]));
  }

  function render() {
    resolve();
    layout();
    renderCount();
    if (panel.style.display === 'flex') {
      renderPanel();
    }
  }

  function prompt() {
    const pages = [...new Set(state.comments.map(comment => comment.path))];
    const lines = [
      `Review of ${project} (${location.origin}), ${state.comments.length} ${state.comments.length === 1 ? 'comment' : 'comments'} on ${pages.length} ${pages.length === 1 ? 'page' : 'pages'}.`,
      'Each quote is text as rendered on the page. Find where it comes from in the source, apply the comment, and tell me where you disagree instead of applying it.',
    ];
    for (const page of pages) {
      const comments = pageComments(page);
      lines.push('', `## ${page} (${comments[0].title})`);
      comments.forEach((comment, index) => {
        const where = [comment.heading && `Under "${comment.heading}"`, comment.source && `rendered by ${comment.source}`].filter(Boolean).join(', ');
        const selector = comment.kind === 'element' ? ` (\`${comment.selector}\`)` : '';
        lines.push('', `${index + 1}. ${comment.kind === 'element' ? 'Element' : 'Text'}${where ? `, ${where.charAt(0).toLowerCase()}${where.slice(1)}` : ''}${selector}`);
        lines.push(`   > ${comment.quote}`);
        lines.push(...comment.text.split('\n').map(line => `   ${line}`));
      });
    }
    if (state.note?.trim()) {
      lines.push('', `General note: ${state.note.trim()}`);
    }
    return lines.join('\n');
  }

  async function copyReview() {
    if (state.comments.length === 0) {
      flash('Nothing to copy yet.');
      return;
    }
    await navigator.clipboard.writeText(prompt());
    flash('Review copied.');
  }

  async function sendReview() {
    if (state.comments.length === 0) {
      flash('Nothing to send yet.');
      return;
    }
    const text = prompt();
    if (text.length > MAX_LINK_PROMPT) {
      await navigator.clipboard.writeText(text);
      flash('Too long for a link, so it was copied instead. Paste it into a Claude session.');
      return;
    }
    const params = new URLSearchParams({ q: text });
    if (folder) {
      params.set('folder', folder);
    }
    window.location.assign(`claude://code/new?${params.toString().replaceAll('+', '%20')}`);
  }

  function clearAll() {
    if (state.comments.length && !window.confirm(`Delete all ${state.comments.length} comments?`)) {
      return;
    }
    save({ comments: [], note: '' });
    render();
  }

  function insideOverlay(event) {
    return event.composedPath().includes(host);
  }

  document.addEventListener('mouseup', (event) => {
    if (!reviewing || insideOverlay(event) || event.altKey) {
      return;
    }
    setTimeout(() => {
      const selection = window.getSelection();
      if (!selection || selection.isCollapsed || !collapse(selection.toString())) {
        bubble.style.display = 'none';
        return;
      }
      pending = anchorFromSelection(selection);
      bubble.style.display = 'block';
      bubble.style.left = `${Math.min(pending.rect.right, window.innerWidth - 90)}px`;
      bubble.style.top = `${Math.max(8, pending.rect.top - 36)}px`;
    });
  });

  document.addEventListener('mousemove', (event) => {
    if (!reviewing || !event.altKey || insideOverlay(event)) {
      outline.style.display = 'none';
      return;
    }
    const rect = event.target.getBoundingClientRect();
    Object.assign(outline.style, { display: 'block', left: `${rect.left}px`, top: `${rect.top}px`, width: `${rect.width}px`, height: `${rect.height}px` });
  });

  document.addEventListener('click', (event) => {
    if (!reviewing || !event.altKey || insideOverlay(event)) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    outline.style.display = 'none';
    openComposer(anchorFromElement(event.target));
  }, true);

  document.addEventListener('keydown', (event) => {
    if (insideOverlay(event)) {
      return;
    }
    if (event.altKey && event.code === 'KeyR') {
      event.preventDefault();
      setReviewing(!reviewing);
    }
    if (event.altKey && event.code === 'KeyS' && state.comments.length > 0) {
      event.preventDefault();
      togglePanel();
    }
    if (event.key === 'Escape') {
      bubble.style.display = 'none';
      outline.style.display = 'none';
    }
  });

  document.addEventListener('keyup', (event) => {
    if (event.key === 'Alt') {
      outline.style.display = 'none';
    }
  });

  let frame = 0;
  const relayout = () => {
    cancelAnimationFrame(frame);
    frame = requestAnimationFrame(layout);
  };
  window.addEventListener('scroll', relayout, { passive: true, capture: true });
  window.addEventListener('resize', relayout);

  let mutationTimer = 0;
  new MutationObserver(() => {
    clearTimeout(mutationTimer);
    mutationTimer = setTimeout(render, 250);
  }).observe(document.body, { childList: true, subtree: true, characterData: true });

  setInterval(() => {
    if (location.pathname !== path) {
      path = location.pathname;
      closeComposer();
      bubble.style.display = 'none';
      render();
    }
  }, 400);

  window.addEventListener('storage', (event) => {
    if (event.key === key) {
      state = load();
      render();
    }
  });

  render();

  window.__review = { prompt, open: () => togglePanel(true) };
  return window.__review;
}

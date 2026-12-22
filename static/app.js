const fonts = ['Literata', 'Source Serif 4', 'Lora', 'Merriweather', 'Inter', 'IBM Plex Sans',
  'Atkinson Hyperlegible', 'JetBrains Mono'];
const settings = {
  theme: ['paper', 'sepia', 'solarized-light', 'latte', 'dark', 'gruvbox', 'nord', 'mocha', 'tokyo-night', 'rose-pine'],
  font: fonts,
  size: ['18px', '20px', '22px', '24px', '26px', '28px'],
  width: ['55ch', '68ch', '80ch', '100ch'],
};
const defaults = { theme: 'paper', font: 'Literata', size: '22px', width: '68ch' };

for (const [name, options] of Object.entries(settings)) {
  const select = document.getElementById(name);
  select.append(...options.map(o => new Option(o)));
  const saved = localStorage.getItem(name);
  select.value = options.includes(saved) ? saved : defaults[name];
  const apply = () => {
    localStorage.setItem(name, select.value);
    const root = document.documentElement;
    if (name === 'theme') root.dataset.theme = select.value;
    else root.style.setProperty('--' + name, name === 'font' ? `"${select.value}"` : select.value);
  };
  select.onchange = apply;
  apply();
}

const nav = document.querySelector('nav');
const main = document.querySelector('section');
let sessions = [];
let current = null; // session id; null follows the most recent one
let shown = '';     // last reply on screen, to know when to scroll

// Creates an element. Text is set with textContent, so it is never parsed as HTML.
function el(tag, className, text) {
  const node = document.createElement(tag);
  node.className = className;
  if (text) node.textContent = text;
  return node;
}

function deleteButton(path, what) {
  const b = el('button', '', '✕');
  b.title = 'Delete ' + what;
  b.onclick = async () => {
    if (!confirm(`Delete this ${what}?`)) return;
    const res = await fetch(path, { method: 'DELETE' });
    if (!res.ok) alert('Delete failed');
  };
  return b;
}

function render() {
  const active = sessions.find(s => s.id === current) ?? sessions[0];

  nav.replaceChildren(...sessions.map(s => {
    const open = el('button', s === active ? 'open on' : 'open', s.name);
    const last = s.replies.at(-1);
    const when = last ? new Date(last.time).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' }) + ' · ' : '';
    open.append(el('div', 'meta', `${when}${s.replies.length} ${s.replies.length === 1 ? 'reply' : 'replies'}`));
    open.onclick = () => { current = s.id; shown = ''; render(); };
    const item = el('div', 'item');
    item.append(open, deleteButton(`api/sessions/${encodeURIComponent(s.id)}`, 'session'));
    return item;
  }));

  const articles = (active?.replies ?? []).map(r => {
    const info = el('div', '');
    info.append(el('div', 'prompt', r.prompt || '(no prompt)'),
      el('div', 'meta', new Date(r.time).toLocaleString()));
    const title = el('div', 'title');
    title.append(info, deleteButton(`api/sessions/${encodeURIComponent(active.id)}/replies/${r.id}`, 'reply'));
    const body = el('div', '');
    body.innerHTML = r.html || ''; // safe: the server's Markdown renderer drops raw HTML
    body.querySelectorAll('a').forEach(a => { a.target = '_blank'; a.rel = 'noreferrer'; });
    const article = el('article', '');
    article.append(title, body);
    return article;
  });
  const position = main.scrollTop;
  main.replaceChildren(...(articles.length ? articles : [el('p', 'meta', 'No replies yet. Send a prompt in Claude Code.')]));

  // Jump to the start of a new reply; otherwise stay where the reader is.
  const last = `${active?.id}/${active?.replies.at(-1)?.id}`;
  if (last !== shown && articles.length) articles.at(-1).scrollIntoView();
  else main.scrollTop = position;
  shown = last;
}

// Only the newest request may update the page.
let latest = 0;
async function load() {
  const mine = ++latest;
  const res = await fetch('api/sessions');
  if (!res.ok || mine !== latest) return;
  sessions = await res.json();
  render();
}

new EventSource('api/events').onmessage = load;

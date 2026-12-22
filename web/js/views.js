// Builds the page elements: the session list and the replies.

// Text is set with textContent, so it is never parsed as HTML.
function element(tag, className, text) {
  const node = document.createElement(tag);
  node.className = className;

  if (text) {
    node.textContent = text;
  }

  return node;
}

function formatTime(time) {
  return new Date(time).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' });
}

function sessionPath(session) {
  return `api/sessions/${encodeURIComponent(session.id)}`;
}

function deleteButton(path, what) {
  const button = element('button', '', '✕');
  button.title = `Delete ${what}`;

  button.onclick = async () => {
    if (!confirm(`Delete this ${what}?`)) {
      return;
    }

    const response = await fetch(path, { method: 'DELETE' });
    if (!response.ok) {
      alert('Delete failed');
    }
  };

  return button;
}

// One entry of the sidebar.
export function sessionItem(session, isActive, onOpen) {
  const count = session.replies.length;
  const last = session.replies.at(-1);

  let details = `${count} ${count === 1 ? 'reply' : 'replies'}`;
  if (last) {
    details = `${formatTime(last.time)} · ${details}`;
  }

  const open = element('button', isActive ? 'open on' : 'open', session.name);
  open.append(element('div', 'meta', details));
  open.onclick = onOpen;

  const item = element('div', 'item');
  item.append(open, deleteButton(sessionPath(session), 'session'));

  return item;
}

// innerHTML is safe here: the server's Markdown renderer drops raw HTML.
function markdownBody(html) {
  const body = element('div', '');
  body.innerHTML = html || '';

  for (const link of body.querySelectorAll('a')) {
    link.target = '_blank';
    link.rel = 'noreferrer';
  }

  return body;
}

// An opened file or pasted text.
export function documentArticle({ name, html }, onClose) {
  const info = element('div', '');
  info.append(
    element('div', 'prompt', name),
    element('div', 'meta', 'Not saved.'),
  );

  const close = element('button', '', '✕');
  close.title = 'Close document';
  close.onclick = onClose;

  const title = element('div', 'title');
  title.append(info, close);

  const article = element('article', '');
  article.append(title, markdownBody(html));

  return article;
}

// One reply, with the prompt as its title.
export function replyArticle(session, reply) {
  const info = element('div', '');
  info.append(
    element('div', 'prompt', reply.prompt || '(no prompt)'),
    element('div', 'meta', formatTime(reply.time)),
  );

  const title = element('div', 'title');
  const path = `${sessionPath(session)}/replies/${reply.id}`;
  title.append(info, deleteButton(path, 'reply'));

  const article = element('article', '');
  article.append(title, markdownBody(reply.html));

  return article;
}

export function emptyMessage() {
  return element('p', 'meta', 'No replies yet. Send a prompt in Claude Code.');
}

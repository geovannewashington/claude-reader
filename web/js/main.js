// Keeps the page in sync with the server.

import { setupSettings } from './settings.js';
import { emptyMessage, replyArticle, sessionItem } from './views.js';

const sidebar = document.querySelector('nav');
const reader = document.querySelector('section');

let sessions = [];
let selectedId = null; // null follows the most recent session
let lastShown = ''; // newest reply on screen, to know when to scroll
let latestRequest = 0;

function render() {
  const active = sessions.find((s) => s.id === selectedId) ?? sessions[0];

  sidebar.replaceChildren(
    ...sessions.map((session) => sessionItem(session, session === active, () => {
      selectedId = session.id;
      lastShown = '';
      render();
    })),
  );

  const articles = (active?.replies ?? []).map((reply) => replyArticle(active, reply));
  const position = reader.scrollTop;
  reader.replaceChildren(...(articles.length ? articles : [emptyMessage()]));

  // Jump to the start of a new reply. Otherwise stay where the reader is.
  const newest = `${active?.id}/${active?.replies.at(-1)?.id}`;
  if (newest !== lastShown && articles.length) {
    articles.at(-1).scrollIntoView();
  } else {
    reader.scrollTop = position;
  }
  lastShown = newest;
}

async function load() {
  const request = ++latestRequest;
  const response = await fetch('api/sessions');

  // Only the newest request may update the page.
  if (!response.ok || request !== latestRequest) {
    return;
  }

  sessions = await response.json();
  render();
}

setupSettings();
new EventSource('api/events').onmessage = load;

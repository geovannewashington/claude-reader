// Keeps the page in sync with the server.

import { cancelRender, setupDocuments } from './document.js';
import { setupSettings } from './settings.js';
import { documentArticle, emptyMessage, replyArticle, sessionItem } from './views.js';

const sidebar = document.querySelector('nav');
const reader = document.querySelector('section');

let sessions = [];
let selectedId = null; // null follows the most recent session
let renderedKey = ''; // what the reader shows, to skip useless rebuilds
let shownSession = null;
let shownReply = 0; // newest reply id seen, to know when to scroll
let latestRequest = 0;
let openDocument = null; // shown instead of the replies

function renderSidebar(active) {
  sidebar.replaceChildren(
    ...sessions.map((session) => {
      const isActive = !openDocument && session === active;

      return sessionItem(session, isActive, () => {
        selectedId = session.id;
        closeDocument();
      });
    }),
  );
}

function render() {
  const active = sessions.find((s) => s.id === selectedId) ?? sessions[0];

  renderSidebar(active);

  // New replies must not replace a document that is being read.
  if (openDocument) {
    return;
  }

  // Rebuilding would lose the text selection and the scroll of code blocks.
  const key = JSON.stringify([active?.id, active?.replies]);
  if (key === renderedKey) {
    return;
  }
  renderedKey = key;

  const articles = (active?.replies ?? []).map((reply) => replyArticle(active, reply));
  const position = reader.scrollTop;
  reader.replaceChildren(...(articles.length ? articles : [emptyMessage()]));

  // Jump to the start of a new reply. Otherwise stay where the reader is.
  const newest = active?.replies.at(-1)?.id ?? 0;
  const isNew = active?.id !== shownSession || newest > shownReply;

  if (isNew && articles.length) {
    articles.at(-1).scrollIntoView();
  } else {
    reader.scrollTop = position;
  }

  shownReply = isNew ? newest : shownReply;
  shownSession = active?.id;
}

function closeDocument() {
  cancelRender();
  openDocument = null;
  renderedKey = '';
  shownSession = null;
  render();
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

function showDocument(doc) {
  openDocument = doc;
  render();
  reader.replaceChildren(documentArticle(doc, closeDocument));
  reader.scrollTop = 0;
}

setupSettings();
setupDocuments(showDocument);
new EventSource('api/events').onmessage = load;

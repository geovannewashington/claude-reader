// Keeps the page in sync with the server.
//
// Each view (a session or an opened document) is an entry in the browser
// history, so the back and forward mouse buttons move between them.

import { cancelRender, setupDocuments } from './document.js';
import { setupSettings } from './settings.js';
import { documentArticle, emptyMessage, replyArticle, sessionItem } from './views.js';

const sidebar = document.querySelector('nav');
const reader = document.querySelector('section');

// Opened documents stay in memory only. The history keeps their position here.
const documents = [];

let sessions = [];
let view = { session: null, document: null }; // null session: the most recent
let renderedKey = ''; // what the reader shows, to skip useless rebuilds
let shownSession = null;
let shownReply = 0; // newest reply id seen, to know when to scroll
let latestRequest = 0;

function renderSidebar(active) {
  sidebar.replaceChildren(
    ...sessions.map((session) => {
      const isActive = view.document === null && session === active;

      return sessionItem(session, isActive, () => {
        goTo({ session: session.id, document: null });
      });
    }),
  );
}

function renderDocument(doc) {
  const key = `document ${view.document}`;
  if (key === renderedKey) {
    return;
  }
  renderedKey = key;

  const close = () => goTo({ session: view.session, document: null });
  reader.replaceChildren(documentArticle(doc, close));
  reader.scrollTop = 0;
}

function renderReplies(active) {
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

function render() {
  const active = sessions.find((s) => s.id === view.session) ?? sessions[0];
  const doc = documents[view.document];

  renderSidebar(active);

  if (doc) {
    renderDocument(doc);
  } else {
    renderReplies(active);
  }
}

function show(newView) {
  cancelRender();
  view = { session: newView.session, document: newView.document };
  renderedKey = '';
  shownSession = null;
  render();

  // Return to where the reader was when leaving this view.
  if (newView.scroll !== undefined) {
    reader.scrollTop = newView.scroll;
  }
}

function goTo(newView) {
  history.replaceState({ ...view, scroll: reader.scrollTop }, '');
  history.pushState(newView, '');
  show(newView);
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

window.addEventListener('popstate', (event) => {
  if (event.state) {
    show(event.state);
  }
});

history.replaceState(view, '');

setupSettings();
setupDocuments((doc) => {
  documents.push(doc);
  goTo({ session: view.session, document: documents.length - 1 });
});
new EventSource('api/events').onmessage = load;

// Lets the reader show any Markdown: a file, a dropped file or pasted text.

let latestRender = 0;

// Makes a render that is still running have no effect.
export function cancelRender() {
  latestRender++;
}

// read is a function, so that reading a file is covered by the same checks.
async function render(name, read, onDocument) {
  const request = ++latestRender;

  try {
    const response = await fetch('api/render', {
      method: 'POST',
      headers: { 'Content-Type': 'text/markdown' },
      body: await read(),
    });

    if (!response.ok) {
      alert(response.status === 413 ? 'The document is too large.' : 'Could not render.');
      return;
    }

    const html = await response.text();
    if (request === latestRender) {
      onDocument({ name, html });
    }
  } catch {
    alert('Could not read or render the document.');
  }
}

function openFile(file, onDocument) {
  if (file) {
    render(file.name, () => file.text(), onDocument);
  }
}

export function setupDocuments(onDocument) {
  const picker = document.getElementById('file-picker');

  document.getElementById('open-file').onclick = () => picker.click();

  picker.onchange = () => {
    openFile(picker.files[0], onDocument);
    picker.value = ''; // so the same file can be opened again
  };

  // Without preventDefault, the browser would leave the page to open the file.
  document.addEventListener('dragover', (event) => event.preventDefault());
  document.addEventListener('drop', (event) => {
    event.preventDefault();
    openFile(event.dataTransfer.files[0], onDocument);
  });

  // The page only sees the clipboard when the user pastes.
  document.addEventListener('paste', (event) => {
    const text = event.clipboardData.getData('text/plain');

    if (text.trim()) {
      event.preventDefault();
      render('Pasted text', () => text, onDocument);
    }
  });
}

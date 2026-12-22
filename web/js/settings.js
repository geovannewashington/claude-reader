// The theme, font, size and width pickers. Choices are saved in the browser.

const settings = {
  theme: {
    fallback: 'paper',
    options: [
      'paper', 'sepia', 'solarized-light', 'latte', 'dark',
      'gruvbox', 'nord', 'mocha', 'tokyo-night', 'rose-pine',
    ],
  },
  font: {
    fallback: 'Literata',
    options: [
      'Literata', 'Source Serif 4', 'Newsreader', 'EB Garamond',
      'Crimson Pro', 'Libre Baskerville', 'Spectral', 'Alegreya',
      'Gentium Book Plus', 'Lora', 'Merriweather',
      'Inter', 'IBM Plex Sans', 'Atkinson Hyperlegible', 'JetBrains Mono',
    ],
  },
  size: {
    fallback: '22px',
    options: ['18px', '20px', '22px', '24px', '26px', '28px'],
  },
  width: {
    fallback: '68ch',
    options: ['55ch', '68ch', '80ch', '100ch'],
  },
  align: {
    fallback: 'center',
    options: ['center', 'left', 'justify'],
  },
};

function apply(name, value) {
  const root = document.documentElement;

  if (name === 'theme') {
    root.dataset.theme = value;
  } else if (name === 'align') {
    root.dataset.align = value;
  } else if (name === 'font') {
    root.style.setProperty('--font', `"${value}"`);
  } else {
    root.style.setProperty(`--${name}`, value);
  }
}

function setupSidebar() {
  const main = document.querySelector('main');
  main.classList.toggle('folded', localStorage.getItem('sidebar') === 'folded');

  document.getElementById('toggle-sidebar').onclick = () => {
    const folded = main.classList.toggle('folded');
    localStorage.setItem('sidebar', folded ? 'folded' : 'open');
  };
}

export function setupSettings() {
  setupSidebar();

  for (const [name, { fallback, options }] of Object.entries(settings)) {
    const select = document.getElementById(name);
    select.append(...options.map((option) => new Option(option)));

    const saved = localStorage.getItem(name);
    select.value = options.includes(saved) ? saved : fallback;
    apply(name, select.value);

    select.onchange = () => {
      localStorage.setItem(name, select.value);
      apply(name, select.value);
    };
  }
}

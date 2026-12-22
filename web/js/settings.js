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
      'Literata', 'Source Serif 4', 'Lora', 'Merriweather',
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
};

function apply(name, value) {
  const root = document.documentElement;

  if (name === 'theme') {
    root.dataset.theme = value;
  } else if (name === 'font') {
    root.style.setProperty('--font', `"${value}"`);
  } else {
    root.style.setProperty(`--${name}`, value);
  }
}

export function setupSettings() {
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

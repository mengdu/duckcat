'use strict';

const THEME_STORAGE_KEY = 'duckcat-theme';
const THEME_COLORS = { light: '#faf9fd', dark: '#121118' };

const preview = document.getElementById('app-preview');
const previewButtons = document.querySelectorAll('[data-preview]');
const themeToggle = document.getElementById('theme-toggle');
const themeMeta = document.querySelector('meta[name="theme-color"]');

function setPreviewMode(mode) {
  const next = mode === 'dark' ? 'dark' : 'light';
  preview.src = `assets/preview-${next}.png`;
  preview.alt = `Duckcat in ${next} mode, showing SQL queries, quick query switching, and a results grid with custom column renderers`;
  previewButtons.forEach((item) => {
    const selected = item.dataset.preview === next;
    item.classList.toggle('active', selected);
    item.setAttribute('aria-pressed', String(selected));
  });
}

function readSavedTheme() {
  try {
    const saved = localStorage.getItem(THEME_STORAGE_KEY);
    return saved === 'light' || saved === 'dark' ? saved : null;
  } catch {
    return null;
  }
}

function applySiteTheme(theme, { persist = false, syncPreview = true } = {}) {
  const next = theme === 'dark' ? 'dark' : 'light';
  document.documentElement.dataset.theme = next;
  if (themeMeta) {
    themeMeta.setAttribute('content', THEME_COLORS[next]);
  }
  if (themeToggle) {
    const actionLabel = next === 'dark' ? 'Switch to light theme' : 'Switch to dark theme';
    themeToggle.setAttribute('aria-label', actionLabel);
    themeToggle.setAttribute('title', actionLabel);
  }
  if (syncPreview) {
    setPreviewMode(next);
  }
  if (persist) {
    try {
      localStorage.setItem(THEME_STORAGE_KEY, next);
    } catch {}
  }
}

const colorSchemeQuery = window.matchMedia ? window.matchMedia('(prefers-color-scheme: dark)') : null;
const initialTheme = document.documentElement.dataset.theme === 'dark' || document.documentElement.dataset.theme === 'light'
  ? document.documentElement.dataset.theme
  : (readSavedTheme() || (colorSchemeQuery?.matches ? 'dark' : 'light'));
applySiteTheme(initialTheme, { persist: false, syncPreview: true });

if (themeToggle) {
  themeToggle.addEventListener('click', () => {
    const current = document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light';
    applySiteTheme(current === 'dark' ? 'light' : 'dark', { persist: true, syncPreview: true });
  });
}

if (colorSchemeQuery?.addEventListener) {
  colorSchemeQuery.addEventListener('change', (event) => {
    if (!readSavedTheme()) {
      applySiteTheme(event.matches ? 'dark' : 'light', { persist: false, syncPreview: true });
    }
  });
}

// Both images are local, so the page also works when opened directly from disk.
previewButtons.forEach((button) => {
  button.addEventListener('click', () => {
    setPreviewMode(button.dataset.preview);
  });
});

const installCommand = 'curl -fsSL https://github.com/mengdu/duckcat/releases/latest/download/install.sh | sh';
const pickers = [...document.querySelectorAll('.download-picker')];
let releaseRequest;

function installerInfo(name) {
  const arm = /arm64|aarch64/i.test(name);
  const x64 = /amd64|x86_64|x64/i.test(name);
  if (!arm && !x64) return null;
  const architecture = arm ? 'arm64' : 'x64';
  const arch = arm ? 'Arm64' : 'x64';
  if (/\.dmg$/i.test(name)) return { architecture, platform: 'macOS', detail: `${arm ? 'Apple silicon' : 'Intel'} · .dmg`, order: arm ? 0 : 1 };
  if (/\.exe$/i.test(name)) return { architecture, platform: 'Windows', detail: `${arch} · installer`, order: arm ? 3 : 2 };
  if (/\.deb$/i.test(name)) return { architecture, platform: 'Linux', detail: `${arch} · .deb`, order: arm ? 5 : 4 };
  if (/\.rpm$/i.test(name)) return { architecture, platform: 'Linux', detail: `${arch} · .rpm`, order: arm ? 7 : 6 };
  return null;
}

// macOS user agents often say "Intel" on Apple silicon too. Only trust
// explicit ARM signals or browser client hints when selecting an architecture.
function inferDevice(browser, hints = {}) {
  const ua = browser.userAgent || '';
  const platform = hints.platform || browser.userAgentData?.platform || browser.platform || '';
  const mobile = browser.userAgentData?.mobile || /Android|iPhone|iPad|iPod/i.test(ua)
    || (/Mac/i.test(platform) && browser.maxTouchPoints > 1);
  if (mobile) return { platform: null, architecture: null };
  let os = null;
  if (/mac/i.test(platform)) os = 'macOS';
  else if (/win/i.test(platform)) os = 'Windows';
  else if (/linux/i.test(platform)) os = 'Linux';
  else if (!platform) {
    if (/Macintosh/i.test(ua)) os = 'macOS';
    else if (/Windows/i.test(ua)) os = 'Windows';
    else if (/Linux/i.test(ua) && !/CrOS/i.test(ua)) os = 'Linux';
  }
  let architecture = null;
  if (hints.bitness === '64') {
    if (/^arm/i.test(hints.architecture || '')) architecture = 'arm64';
    else if (/^x86/i.test(hints.architecture || '')) architecture = 'x64';
  }
  if (!architecture && /arm64|aarch64/i.test(platform + ' ' + ua)) architecture = 'arm64';
  if (!architecture && os === 'Linux' && /x86_64|amd64/i.test(platform + ' ' + ua)) architecture = 'x64';
  return { platform: os, architecture };
}

async function detectDevice(browser) {
  const fallback = inferDevice(browser);
  if (!fallback.platform || !browser.userAgentData?.getHighEntropyValues) return fallback;
  let timer;
  try {
    const hints = await Promise.race([
      browser.userAgentData.getHighEntropyValues(['architecture', 'bitness', 'platform']),
      new Promise((resolve) => { timer = setTimeout(() => resolve({}), 1500); }),
    ]);
    return inferDevice(browser, hints);
  } catch {
    return fallback;
  } finally {
    clearTimeout(timer);
  }
}

function selectInstallers(installers, device) {
  if (!device.platform) return installers;
  const sameOS = installers.filter((installer) => installer.platform === device.platform);
  if (!device.architecture) return sameOS;
  const matching = sameOS.filter((installer) => installer.architecture === device.architecture);
  return matching.length ? matching : sameOS;
}

function updateDownloadDevice(device) {
  document.querySelectorAll('[data-download-label]').forEach((label) => {
    label.textContent = device.platform ? `Download for ${device.platform}` : 'Download Duckcat';
  });
  pickers.forEach((picker) => {
    picker.querySelector('.copy-install').hidden = device.platform !== 'Linux';
  });
  return device;
}
const deviceReady = detectDevice(navigator).then(updateDownloadDevice);

function formatAssetSize(bytes) {
  if (!Number.isFinite(bytes) || bytes < 0) return 'Size unavailable';
  const units = ['B', 'KB', 'MB', 'GB'];
  const unit = bytes === 0 ? 0 : Math.max(0, Math.min(Math.floor(Math.log10(bytes) / 3), units.length - 1));
  const value = bytes / (1000 ** unit);
  return `${new Intl.NumberFormat('en-US', { maximumFractionDigits: unit === 0 ? 0 : 1 }).format(value)} ${units[unit]}`;
}

function formatDownloadCount(count) {
  if (!Number.isSafeInteger(count) || count < 0) return 'Downloads unavailable';
  return `${new Intl.NumberFormat('en-US').format(count)} ${count === 1 ? 'download' : 'downloads'}`;
}

function renderDownloadsTable(installers, release) {
  const rows = installers.map((installer) => {
    const row = document.createElement('tr');
    const architecture = installer.platform === 'macOS'
      ? (installer.architecture === 'arm64' ? 'Apple silicon' : 'Intel')
      : (installer.architecture === 'arm64' ? 'Arm64' : 'x64');
    const packageType = installer.detail.split(' · ')[1];
    const values = [installer.platform, architecture, packageType, formatAssetSize(installer.size), formatDownloadCount(installer.downloads)];
    values.forEach((value) => {
      const cell = document.createElement('td');
      cell.textContent = value;
      row.append(cell);
    });
    const action = document.createElement('td');
    const link = document.createElement('a');
    link.href = installer.url;
    link.className = 'table-download-link';
    link.textContent = 'Download ↓';
    link.setAttribute('aria-label', `Download Duckcat for ${installer.platform}, ${architecture}, ${packageType}`);
    action.append(link);
    row.append(action);
    return row;
  });
  document.getElementById('downloads-table-body').replaceChildren(...rows);
  document.querySelector('.downloads-table-wrap').hidden = false;
  document.getElementById('downloads-table-status').textContent = `Latest release · ${release.tag_name} · ${installers.length} installers`;
}

async function loadRelease() {
  if (releaseRequest) return releaseRequest;
  pickers.forEach((picker) => { picker.querySelector('.release-status').textContent = 'Finding the latest release…'; });
  document.getElementById('downloads-table-status').textContent = 'Loading the latest installers…';
  document.querySelector('.downloads-retry').hidden = true;
  releaseRequest = (async () => {
    try {
      const response = await fetch('https://api.github.com/repos/mengdu/duckcat/releases/latest', {
        headers: { Accept: 'application/vnd.github+json' },
        signal: AbortSignal.timeout(10000),
      });
      if (!response.ok) throw new Error('Release unavailable');
      const release = await response.json();
      const installers = (release.assets || []).flatMap((asset) => {
        const info = installerInfo(asset.name);
        // Only use download links belonging to this repository.
        if (!info || !asset.browser_download_url?.startsWith('https://github.com/mengdu/duckcat/releases/download/')) return [];
        return [{ ...info, url: asset.browser_download_url, size: asset.size, downloads: asset.download_count }];
      }).sort((a, b) => a.order - b.order);
      if (!installers.length) throw new Error('No installers');
      renderDownloadsTable(installers, release);
      const device = await deviceReady;
      const visibleInstallers = selectInstallers(installers, device);
      const architectureMissing = device.architecture && visibleInstallers.length > 0
        && !visibleInstallers.some((installer) => installer.architecture === device.architecture);
      let status = `Latest release · ${release.tag_name}`;
      if (device.platform) status += ` · ${device.platform}`;
      if (architectureMissing) status += ` · No ${device.architecture === 'arm64' ? 'Arm64' : 'x64'} installer; other builds below.`;
      if (!visibleInstallers.length) status += ' · No matching installer. See all downloads below.';
      pickers.forEach((picker) => {
        picker.querySelector('.release-status').textContent = status;
        const links = visibleInstallers.map((installer) => {
          const link = document.createElement('a');
          link.className = 'installer-link';
          link.href = installer.url;
          const title = document.createElement('strong');
          title.textContent = installer.platform;
          const description = document.createElement('span');
          description.textContent = installer.detail;
          const heading = document.createElement('span');
          heading.className = 'installer-heading';
          heading.append(title, description);
          const stats = document.createElement('span');
          stats.className = 'installer-stats';
          const size = document.createElement('span');
          size.textContent = formatAssetSize(installer.size);
          const downloads = document.createElement('span');
          downloads.textContent = formatDownloadCount(installer.downloads);
          stats.append(size, downloads);
          link.append(heading, stats);
          return link;
        });
        picker.querySelector('.release-assets').replaceChildren(...links);
      });
    } catch {
      pickers.forEach((picker) => {
        picker.querySelector('.release-status').textContent = 'Couldn’t load installers. Get the latest release on GitHub below.';
      });
      document.getElementById('downloads-table-status').textContent = 'Couldn’t load installers. Try again or view the release on GitHub.';
      document.querySelector('.downloads-retry').hidden = false;
      releaseRequest = null; // Allow another attempt when the menu is reopened.
    }
  })();
  return releaseRequest;
}

pickers.forEach((picker) => {
  picker.addEventListener('toggle', () => {
    if (!picker.open) return;
    pickers.forEach((other) => { if (other !== picker) other.open = false; });
    loadRelease();
  });
  picker.querySelector('.copy-install').addEventListener('click', async () => {
    const feedback = picker.querySelector('.copy-feedback');
    try {
      await navigator.clipboard.writeText(installCommand);
      feedback.textContent = 'Copied to clipboard.';
    } catch {
      feedback.textContent = installCommand;
    }
  });
});
document.addEventListener('click', (event) => {
  pickers.forEach((picker) => { if (!picker.contains(event.target)) picker.open = false; });
});
document.addEventListener('keydown', (event) => {
  if (event.key !== 'Escape') return;
  pickers.forEach((picker) => {
    if (picker.open) {
      picker.open = false;
      picker.querySelector('summary').focus();
    }
  });
});

// Fetch the public star count independently of the release picker.
async function loadGitHubStars() {
  const count = document.getElementById('github-star-count');
  const link = count.closest('a');
  try {
    const response = await fetch('https://api.github.com/repos/mengdu/duckcat', {
      headers: { Accept: 'application/vnd.github+json' },
      signal: AbortSignal.timeout(10000),
    });
    if (!response.ok) throw new Error('Repository unavailable');
    const repository = await response.json();
    const stars = repository.stargazers_count;
    if (!Number.isSafeInteger(stars) || stars < 0) throw new Error('Invalid star count');
    count.textContent = new Intl.NumberFormat('en-US').format(stars);
    link.setAttribute('aria-label', `Star Duckcat on GitHub (${count.textContent} stars)`);
    link.title = `${count.textContent} stars on GitHub`;
  } catch {
    count.textContent = '↗';
    link.title = 'View Duckcat on GitHub';
  }
}
loadGitHubStars();

const themeImage = document.getElementById('theme-preview-image');
const themeDescriptions = {
  "Duckcat": "A familiar place to start.",
  "The Matrix": "Phosphor greens, terminal spirit.",
  "Claude": "Warm tones for a quieter workspace.",
  "Qoder": "A little green. A little more focus.",
  "Grok Bot": "Crisp surfaces. Warm terminal code.",
  "Cursor": "A minimal workspace with a touch of blue.",
  "Purple Gold": "Deep purple with a golden accent.",
  "Jack-o'-Lantern": "Candlelight orange for late-night queries.",
  "Witch's Brew": "A little purple. A little potion green.",
  "Blood Moon": "Crimson accents for after-hours exploration.",
  "GTA VI": "Graphite surfaces with mission-gold accents.",
  "One Dark Pro": "A classic palette for everyday exploration."
};
const themeSelect = document.getElementById('theme-select');
themeSelect.addEventListener('change', () => {
  const option = themeSelect.selectedOptions[0];
  const name = option.dataset.themeName;
  const src = `assets/${option.value}`;
  themeImage.src = src;
  themeImage.alt = `Column Renderers query and results in the ${name} dark theme`;
  themeImage.closest('button').dataset.fullImage = src;
  document.getElementById('theme-caption').textContent = `${name} · ${themeDescriptions[name]}`;
  themeSelect.parentElement.style.setProperty('--selected-theme-color', option.dataset.themeColor);
});

const screenshotDialog = document.querySelector('.screenshot-dialog');
document.querySelectorAll('[data-full-image]').forEach((button) => {
  button.addEventListener('click', () => {
    const image = screenshotDialog.querySelector('img');
    image.src = button.dataset.fullImage;
    image.alt = button.querySelector('img').alt;
    screenshotDialog.querySelector('.dialog-caption').textContent = image.alt;
    screenshotDialog.showModal();
  });
});
screenshotDialog.querySelector('.dialog-close').addEventListener('click', () => screenshotDialog.close());
screenshotDialog.addEventListener('click', (event) => {
  if (event.target === screenshotDialog || event.target.classList.contains('dialog-stage')) {
    screenshotDialog.close();
  }
});

// Share one release request between the complete table and both device menus.
document.querySelector('.downloads-retry').addEventListener('click', loadRelease);
loadRelease();

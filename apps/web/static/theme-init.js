// Applies the saved light/dark mode before the first paint (FR-1203, FR-1204). It replaces
// the inline script mode-watcher would inject, which the Content Security Policy blocks
// (NFR-208, ADR-0034): a same-origin file is allowed by `script-src 'self'`. Same keys and
// defaults as the <ModeWatcher /> in the root layout.
(function () {
	var root = document.documentElement;
	var mode = 'system';
	try {
		mode = localStorage.getItem('mode-watcher-mode') || 'system';
	} catch {
		// Storage blocked (private mode, policy): keep the system mode.
	}
	var light =
		mode === 'light' ||
		(mode === 'system' && window.matchMedia('(prefers-color-scheme: light)').matches);
	if (light) root.classList.remove('dark');
	else root.classList.add('dark');
	root.style.colorScheme = light ? 'light' : 'dark';
})();

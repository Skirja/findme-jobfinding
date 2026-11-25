// Shows the cold-load splash (src/app.html, static/splash.css) only on the SPA fallback page,
// whose app container holds nothing but SvelteKit's start script. Prerendered pages already
// carry their content, so the splash is removed there and never covers it. A separate file
// because the Content Security Policy blocks inline scripts (NFR-208, ADR-0034); the app
// removes the splash itself once it has mounted (hideSplash in src/lib/components/shell).
// On a browser with the session hint (localStorage "findme.session.hint", SESSION_HINT_KEY in
// src/lib/session.svelte.ts) the shell holds its frame behind the splash, so the splash is
// marked `data-hint` and static/splash.css shows it at once instead of after 1 s.
(function () {
	var splash = document.getElementById('splash');
	if (!splash) return;
	var app = splash.previousElementSibling;
	var rendered = false;
	if (app) {
		for (var i = 0; i < app.children.length; i++) {
			if (app.children[i].tagName !== 'SCRIPT') rendered = true;
		}
	}
	if (rendered) {
		splash.remove();
		return;
	}
	var hinted = false;
	try {
		hinted = window.localStorage.getItem('findme.session.hint') === '1';
	} catch {
		// A blocked storage has no hint, like the session's own read of it.
	}
	if (hinted) splash.setAttribute('data-hint', '');
	// hideSplash() keeps a splash that has started to show for a minimum time from this moment.
	splash.setAttribute('data-on-at', String(performance.now()));
	splash.setAttribute('data-state', 'on');
})();

// Shows the cold-load splash (src/app.html, static/splash.css) only on the SPA fallback page,
// whose app container holds nothing but SvelteKit's start script. Prerendered pages already
// carry their content, so the splash is removed there and never covers it. A separate file
// because the Content Security Policy blocks inline scripts (NFR-208, ADR-0034); the app
// removes the splash itself once it has mounted (hideSplash in src/lib/components/shell).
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
	if (rendered) splash.remove();
	else splash.setAttribute('data-state', 'on');
})();

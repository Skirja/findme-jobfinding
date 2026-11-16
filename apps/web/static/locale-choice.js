// Remembers a language picked in the switcher even before the app has hydrated (TC-UI-1201).
// Prerendered pages show the switcher's plain links at once, and the Svelte click handler
// (`LanguageSwitcher`, `rememberLocale` in #lib/i18n) only exists after hydration, so an early
// click would load the other locale without storing the choice. app.html loads this listener
// with `defer`: it runs as soon as the document is parsed, while the app's modules still load, and
// does not hold up the first paint. It only stores the choice and lets the link work.
// The key mirrors LOCALE_CHOICE_KEY in #lib/i18n.
document.addEventListener(
	'click',
	(event) => {
		if (event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) return;
		const link = event.target instanceof Element ? event.target.closest('a[data-locale-choice]') : null;
		if (!link) return;
		try {
			localStorage.setItem('findme-locale', link.getAttribute('data-locale-choice'));
		} catch {
			// Storage can be disabled; the URL still carries the locale.
		}
	},
	{ capture: true }
);

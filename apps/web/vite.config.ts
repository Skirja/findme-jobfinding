import { paraglideVitePlugin } from '@inlang/paraglide-js';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vitest/config';
import { playwright } from '@vitest/browser-playwright';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { loadEnv } from 'vite';

const GATEWAY = 'http://localhost:8080';
const DEV_ORIGIN = 'http://localhost:8080';

/**
 * Origin for absolute URLs (canonical, Open Graph, hreflang) in prerendered pages: the
 * environment first, then the repository-root `.env` (Vite only exposes `VITE_*` itself).
 */
function webOrigin(mode: string, command: string): string {
	const fromEnv =
		process.env.FINDME_WEB_ORIGIN || loadEnv(mode, '../..', 'FINDME_').FINDME_WEB_ORIGIN;
	if (fromEnv) return fromEnv;
	if (command === 'build') {
		console.warn(`FINDME_WEB_ORIGIN is not set; prerendered URLs use ${DEV_ORIGIN}.`);
	}
	return DEV_ORIGIN;
}

export default defineConfig(({ mode, command }) => ({
	// VITE_* variables (for example VITE_FINDME_OAUTH_PROVIDERS) come from the repository-root .env.
	envDir: '../..',
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			adapter: adapter({ fallback: '200.html', strict: true }),
			paths: { origin: webOrigin(mode, command) }
		}),

		paraglideVitePlugin({
			project: './project.inlang',
			outdir: './src/lib/paraglide',
			emitTsDeclarations: true,
			// Owner decision (F3): the locale lives in the URL (`id` unprefixed, `en` under `/en`).
			// The switcher stores an explicit choice itself (#lib/i18n), so no cookie strategy.
			strategy: ['url', 'baseLocale'],
			trailingSlash: 'never'
		})
	],
	server: {
		// IPv4 loopback: Node resolves `localhost` to ::1 on some hosts, which Traefik in Docker
		// (host.docker.internal) cannot reach.
		host: '127.0.0.1',
		// Same-origin in dev: forward everything the gateway owns to Traefik (TDD §7.4).
		proxy: {
			'/api': GATEWAY,
			'/ws': { target: GATEWAY, ws: true },
			'/.well-known': GATEWAY,
			'/webhooks': GATEWAY,
			'/sitemap.xml': GATEWAY,
			'/sitemaps': GATEWAY,
			'/robots.txt': GATEWAY
		}
	},
	test: {
		expect: { requireAssertions: true },
		projects: [
			{
				extends: './vite.config.ts',
				test: {
					name: 'client',
					browser: {
						enabled: true,
						provider: playwright(),
						instances: [{ browser: 'chromium', headless: true }]
					},
					include: ['src/**/*.svelte.{test,spec}.{js,ts}'],
					exclude: ['src/lib/server/**']
				}
			},

			{
				extends: './vite.config.ts',
				test: {
					name: 'server',
					environment: 'node',
					include: ['src/**/*.{test,spec}.{js,ts}'],
					exclude: ['src/**/*.svelte.{test,spec}.{js,ts}']
				}
			}
		]
	}
}));

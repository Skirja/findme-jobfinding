import { paraglideVitePlugin } from '@inlang/paraglide-js';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vitest/config';
import { playwright } from '@vitest/browser-playwright';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';

const GATEWAY = 'http://localhost:8080';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			adapter: adapter({ fallback: '200.html', strict: true }),
			// Absolute URLs (canonical, Open Graph) in prerendered pages use this origin.
			paths: { origin: process.env.FINDME_WEB_ORIGIN ?? 'http://localhost:8080' }
		}),

		paraglideVitePlugin({
			project: './project.inlang',
			outdir: './src/lib/paraglide',
			emitTsDeclarations: true,
			// Owner decision (F3): the locale lives in the URL (`id` unprefixed, `en` under `/en`);
			// the cookie remembers the last explicit choice for the next visit to an unprefixed URL.
			strategy: ['url', 'cookie', 'baseLocale'],
			trailingSlash: 'never'
		})
	],
	server: {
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
});

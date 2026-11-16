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
function webOrigin(mode: string, command: string, warn = true): string {
	const fromEnv =
		process.env.FINDME_WEB_ORIGIN || loadEnv(mode, '../..', 'FINDME_').FINDME_WEB_ORIGIN;
	if (fromEnv) return fromEnv;
	if (command === 'build' && warn) {
		console.warn(`FINDME_WEB_ORIGIN is not set; prerendered URLs use ${DEV_ORIGIN}.`);
	}
	return DEV_ORIGIN;
}

/**
 * Origin of the object storage browsers reach (`FINDME_S3_PUBLIC_ENDPOINT`): presigned uploads
 * PUT to it and presigned images, resumes and videos load from it, so the CSP allows it. Like
 * the web origin, it is fixed at build time.
 */
function storageOrigin(mode: string): string {
	const raw =
		process.env.FINDME_S3_PUBLIC_ENDPOINT ||
		loadEnv(mode, '../..', 'FINDME_').FINDME_S3_PUBLIC_ENDPOINT ||
		'http://localhost:3900';
	return new URL(raw).origin;
}

/**
 * Content Security Policy of every page (NFR-208, TDD §5.6, ADR-0034). SvelteKit adds the
 * hashes of the inline scripts it generates and writes the policy as a `<meta>` tag into the
 * prerendered pages and the SPA fallback; Traefik adds `frame-ancestors` as a header, which a
 * `<meta>` policy cannot carry. Inline `style` attributes (component libraries) are allowed;
 * scripts are not.
 */
type CspConfig = NonNullable<NonNullable<Parameters<typeof sveltekit>[0]>['csp']>;

function contentSecurityPolicy(mode: string, origin: string): CspConfig {
	// The storage origin is a build-time value, not a literal: typed as one source like 'self'.
	const storage = storageOrigin(mode) as 'self';
	// The chat socket is same-origin (`ws(s)://<web origin>/ws`). CSP Level 3 matches it with
	// 'self', older WebKit does not: name the socket origin explicitly.
	const web = new URL(origin);
	const socket = `${web.protocol === 'https:' ? 'wss:' : 'ws:'}//${web.host}` as 'self';
	return {
		mode: 'hash' as const,
		directives: {
			'default-src': ['self' as const],
			'script-src': ['self' as const],
			'style-src': ['self' as const, 'unsafe-inline' as const],
			// CMS covers and organization media may be any https URL an admin or owner entered.
			'img-src': ['self' as const, 'data:' as const, 'blob:' as const, 'https:' as const, storage],
			'media-src': ['self' as const, 'blob:' as const, storage],
			'font-src': ['self' as const, 'data:' as const],
			'connect-src': ['self' as const, socket, storage],
			'object-src': ['none' as const],
			'base-uri': ['self' as const],
			'form-action': ['self' as const],
			'worker-src': ['self' as const, 'blob:' as const],
			'manifest-src': ['self' as const]
		}
	};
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
			paths: { origin: webOrigin(mode, command) },
			csp: contentSecurityPolicy(mode, webOrigin(mode, command, false))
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

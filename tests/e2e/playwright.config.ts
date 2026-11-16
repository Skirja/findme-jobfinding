import { defineConfig, devices } from '@playwright/test';

const stackURL = process.env.E2E_STACK_URL ?? 'http://localhost:8080';

export default defineConfig({
	webServer: {
		command: 'pnpm --filter @findme/web build && pnpm --filter @findme/web preview',
		port: 4173,
		reuseExistingServer: !process.env.CI
	},
	use: { baseURL: 'http://localhost:4173' },
	testMatch: '**/*.e2e.{ts,js}',
	projects: [
		// UI tests against the static build (no backend).
		{ name: 'chromium', testDir: 'ui', use: { ...devices['Desktop Chrome'] } },
		{ name: 'mobile', testDir: 'ui', use: { ...devices['Pixel 7'] } },
		// User journeys against the running stack behind the gateway (`pnpm dev` or
		// `pnpm dev:docker`), with Mailpit for emails.
		{
			name: 'stack',
			testDir: 'stack',
			testIgnore: 'security/**',
			use: { ...devices['Desktop Chrome'], baseURL: stackURL }
		},
		// Q1 full role journeys (ADR-0033) against the stack, on a desktop and a mobile
		// viewport. Each journey creates its own uniquely named data.
		{
			name: 'journeys',
			testDir: 'journeys',
			use: { ...devices['Desktop Chrome'], baseURL: stackURL }
		},
		{
			name: 'journeys-mobile',
			testDir: 'journeys',
			use: { ...devices['Pixel 7'], baseURL: stackURL }
		},
		// Q2 security gate (ADR-0034) against the same stack: one worker, after the journeys, so
		// its hundreds of calls from one IP and its seeded sign-ins never race them for the rate
		// limits. Alone: `--project security --no-deps`.
		{
			name: 'security',
			testDir: 'stack/security',
			workers: 1,
			dependencies: ['stack', 'journeys', 'journeys-mobile'],
			use: { ...devices['Desktop Chrome'], baseURL: stackURL }
		}
	],
	reporter: process.env.CI ? [['html', { open: 'never' }], ['github']] : 'list'
});

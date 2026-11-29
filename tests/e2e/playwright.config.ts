import { defineConfig, devices } from '@playwright/test';

// E2E_WEB_PORT lets parallel worktrees serve their own static build side by side.
const webPort = Number(process.env.E2E_WEB_PORT ?? 4173);
const stackURL = process.env.E2E_STACK_URL ?? 'http://localhost:8080';

export default defineConfig({
	webServer: {
		command: `pnpm --filter @findme/web build && pnpm --filter @findme/web preview --port ${webPort} --strictPort`,
		port: webPort,
		// The static build alone can take over a minute on a busy machine.
		timeout: 180_000,
		reuseExistingServer: !process.env.CI
	},
	use: { baseURL: `http://localhost:${webPort}` },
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
			testIgnore: ['security/**', '**/web-vitals-*.e2e.ts', '**/u7-overflow-320.e2e.ts'],
			use: { ...devices['Desktop Chrome'], baseURL: stackURL }
		},
		// Core Web Vitals (Q3, ADR-0035) are timing assertions under a 4x CPU slowdown: they
		// run after the stack journeys, one test at a time, so other workers do not compete
		// for the CPU. Alone: `playwright test --project vitals --no-deps`.
		{
			name: 'vitals',
			testDir: 'stack',
			testMatch: '**/web-vitals-*.e2e.ts',
			dependencies: ['stack'],
			fullyParallel: false,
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
		// U7 (UI-13, design doc §C U7): the phone layout at its narrowest width, 320×640 with touch,
		// otherwise the mobile device. TC-UX-701 runs the Q1 role journeys there and TC-UX-702
		// checks every page for horizontal overflow, both against the stack.
		// The journeys carry the @TC-UX-701 tag, so `--project=mobile-320 -g TC-UX-701` selects them.
		{
			name: 'mobile-320',
			testDir: '.',
			testMatch: ['journeys/**/*.e2e.ts', 'stack/u7-overflow-320.e2e.ts'],
			use: { ...devices['Pixel 7'], viewport: { width: 320, height: 640 }, baseURL: stackURL }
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

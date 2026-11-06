import { defineConfig } from '@playwright/test';

export default defineConfig({
	webServer: {
		command: 'pnpm --filter @findme/web build && pnpm --filter @findme/web preview',
		port: 4173,
		reuseExistingServer: !process.env.CI
	},
	testMatch: '**/*.e2e.{ts,js}',
	reporter: process.env.CI ? [['html', { open: 'never' }], ['github']] : 'list'
});

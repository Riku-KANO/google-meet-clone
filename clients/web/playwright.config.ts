import { defineConfig } from '@playwright/test';

export default defineConfig({
	testDir: 'e2e',
	webServer: {
		command: 'pnpm run preview -- --host --port 4174',
		port: 4174,
		reuseExistingServer: false,
		timeout: 120000
	},
	use: {
		baseURL: 'http://localhost:4174',
		trace: 'retain-on-failure'
	}
});

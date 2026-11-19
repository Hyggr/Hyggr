// Smoke tests: the built app (web/dist) in a phone-sized Chromium.
// Run with `mise run test:web`, which builds the app first.
import { defineConfig, devices } from '@playwright/test';

const port = 4173;

export default defineConfig({
	testDir: 'tests',
	forbidOnly: !!process.env.CI,
	reporter: process.env.CI ? 'github' : 'list',
	use: { baseURL: `http://127.0.0.1:${port}`, trace: 'retain-on-failure' },
	// Mobile first, so test at phone size (Pixel 7 runs on Chromium).
	projects: [{ name: 'phone', use: { ...devices['Pixel 7'] } }],
	webServer: {
		command: `pnpm exec vite preview --host 127.0.0.1 --port ${port} --strictPort`,
		url: `http://127.0.0.1:${port}`,
		reuseExistingServer: !process.env.CI
	}
});

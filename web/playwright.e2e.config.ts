// End-to-end tests (web/e2e): the main user flows through the whole app, with
// the real Go server, Synapse and PostgreSQL. Run with `mise run test:e2e`,
// which builds the app first; start the containers with `mise run up` before.
//
// The Go server and the app run on their own ports (3100 and 4175) and the
// server has its own bot, so this works next to `mise run dev`. They share the
// containers' databases with it: every test makes new accounts and events with
// unique names.
//
// Both are always started fresh, so the tests never run against an old build
// left on those ports: close `mise run test:e2e:ui` before `mise run test:e2e`.
import { defineConfig, devices } from '@playwright/test';

const webPort = 4175;
const serverPort = 3100;
const baseURL = `http://127.0.0.1:${webPort}`;

export default defineConfig({
	testDir: 'e2e',
	forbidOnly: !!process.env.CI,
	reporter: process.env.CI ? 'github' : 'list',
	// Each test waits on Synapse syncs, which take a few seconds.
	timeout: 60_000,
	expect: { timeout: 15_000 },
	retries: process.env.CI ? 1 : 0,
	// Dates are shown in the browser's language and timezone: fix both, so the
	// tests can check them.
	use: {
		baseURL,
		locale: 'en-GB',
		timezoneId: 'Europe/Copenhagen',
		trace: 'retain-on-failure'
	},
	// Mobile first, so test at phone size (Pixel 7 runs on Chromium).
	projects: [{ name: 'phone', use: { ...devices['Pixel 7'] } }],
	webServer: [
		{
			command: 'go run ./cmd/hyggr',
			cwd: '../server',
			url: `http://127.0.0.1:${serverPort}/api/health`,
			// The first `go run` compiles the server.
			timeout: 180_000,
			reuseExistingServer: false,
			env: {
				HYGGR_ADDR: `127.0.0.1:${serverPort}`,
				// Invite links point at the app under test.
				HYGGR_PUBLIC_URL: baseURL,
				// A bot of its own: logging in as the dev server's bot, on the
				// same device, would sign that one out.
				HYGGR_BOT_USERNAME: 'hyggrbot-e2e'
			}
		},
		{
			command: `pnpm exec vite preview --host 127.0.0.1 --port ${webPort} --strictPort`,
			url: baseURL,
			reuseExistingServer: false,
			env: { HYGGR_API_PROXY: `http://127.0.0.1:${serverPort}` }
		}
	]
});

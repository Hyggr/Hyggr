// Do the pages load at all? Catches a broken build or a crash on startup, e.g.
// a dependency that fails in the browser, which type checks can't see.
// No Go server or Synapse runs here, so failed requests to them are expected.
import { expect, test, type Page } from '@playwright/test';

/** Collects uncaught errors and console errors, except failed requests. */
function watchForErrors(page: Page): string[] {
	const errors: string[] = [];
	page.on('pageerror', (e) => errors.push(`Uncaught: ${e.message}`));
	page.on('console', (m) => {
		if (m.type() === 'error' && !m.text().startsWith('Failed to load resource')) {
			errors.push(`console.error: ${m.text()}`);
		}
	});
	return errors;
}

const pages = [
	{ path: '/', button: 'Login' },
	{ path: '/register', button: 'Register' }
];

for (const { path, button } of pages) {
	test(`${path} loads without errors`, async ({ page }) => {
		const errors = watchForErrors(page);
		await page.goto(path);
		// First, so a crash on startup is reported as itself, not as a missing heading.
		expect(errors).toEqual([]);
		await expect(page.getByRole('heading', { name: 'Hyggr', exact: true })).toBeVisible();
		await expect(page.getByRole('button', { name: button, exact: true })).toBeVisible();
		expect(errors).toEqual([]);
	});
}

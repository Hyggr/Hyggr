// Steps the end-to-end tests share. They go through the app like a person
// would, so a test reads as the flow it checks.
import { test as base, expect, type BrowserContext, type Page } from '@playwright/test';

/**
 * Playwright's `test`, plus `newPage`: opens a page in a browser of its own,
 * for a second person in the test. Its context gets the same settings as the
 * test's own page (the phone, language and timezone in the config), which
 * `browser.newContext()` alone wouldn't give it, and is closed after the test.
 */
export const test = base.extend<{
	/** `timezoneId` gives this person another timezone than the config's. */
	newPage: (options?: { timezoneId?: string }) => Promise<Page>;
}>({
	newPage: async ({ browser }, use, testInfo) => {
		const {
			baseURL,
			locale,
			timezoneId,
			viewport,
			userAgent,
			deviceScaleFactor,
			isMobile,
			hasTouch
		} = testInfo.project.use;
		const contexts: BrowserContext[] = [];
		await use(async (options = {}) => {
			const context = await browser.newContext({
				baseURL,
				locale,
				timezoneId: options.timezoneId ?? timezoneId,
				viewport,
				userAgent,
				deviceScaleFactor,
				isMobile,
				hasTouch
			});
			contexts.push(context);
			return context.newPage();
		});
		await Promise.all(contexts.map((context) => context.close()));
	}
});

/**
 * A name no earlier run has used: the tests share Synapse and the database
 * with each other and with `mise run dev`, and nothing is deleted afterwards.
 */
export function unique(prefix: string): string {
	return `${prefix}${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}`;
}

/** Registers a new account on the register page and waits for the home page. */
export async function register(page: Page, displayName: string) {
	await page.goto('/register');
	await page.getByRole('textbox', { name: 'Username' }).fill(unique('e2e'));
	await page.getByRole('textbox', { name: 'Display name' }).fill(displayName);
	await page.getByLabel('Password').fill('correct horse battery');
	await page.getByRole('button', { name: 'Register', exact: true }).click();
	await expect(page.getByRole('heading', { name: 'Plan Your Events' })).toBeVisible();
}

export interface NewEvent {
	title: string;
	/** YYYY-MM-DD and HH:MM, as the date and time fields take them. */
	date?: string;
	time?: string;
	location?: string;
	description?: string;
}

/** Creates an event from the home page and waits for its page to open. */
export async function createEvent(page: Page, event: NewEvent) {
	// The home page also has a "Create event" button in its dev box below.
	await page.getByRole('button', { name: 'Create event' }).first().click();
	await expect(page.getByRole('heading', { name: 'Create an event' })).toBeVisible();

	await page.getByLabel("What's happening?").fill(event.title);
	if (event.date) await page.getByLabel('Date').fill(event.date);
	if (event.time) await page.getByLabel('Time').fill(event.time);
	if (event.location) await page.getByLabel('Where?').fill(event.location);
	if (event.description) await page.getByLabel('Description').fill(event.description);
	await page.getByRole('button', { name: 'Create event' }).click();

	await expect(page).toHaveURL(/\/event\//);
	await expect(eventTitle(page, event.title)).toBeVisible();
}

/** The event page's title, which opens and closes its details when tapped. */
export function eventTitle(page: Page, title: string) {
	return page.getByRole('button', { name: title, exact: true });
}

/** Opens the event's details: who's coming, the invite link, the edit button. */
export async function openDetails(page: Page, title: string) {
	const button = eventTitle(page, title);
	await expect(button).toHaveAttribute('aria-expanded', /.*/);
	if ((await button.getAttribute('aria-expanded')) !== 'true') await button.click();
	await expect(button).toHaveAttribute('aria-expanded', 'true');
}

/**
 * As the organiser, on the event's page: puts a name on the participant list
 * and returns the event's invite link.
 */
export async function inviteParticipant(page: Page, title: string, name: string): Promise<string> {
	await openDetails(page, title);
	await page.getByRole('button', { name: '+ Add participant' }).click();
	await page.getByLabel("Participant's name").fill(name);
	await page.getByRole('button', { name: 'Add', exact: true }).click();
	await expect(page.getByText(`${name} hasn't answered yet`)).toBeVisible();

	const link = page.getByRole('textbox', { name: 'Invite link' });
	await expect(link).toHaveValue(/\/invitation\?token=/);
	return link.inputValue();
}

/**
 * In a browser of their own (nobody signed in, opened with the `newPage`
 * fixture), opens the invite link, joins and
 * picks `name` from the participant list. Returns the participant's page, on
 * the event's page.
 */
export async function acceptInvite(
	newPage: () => Promise<Page>,
	link: string,
	name: string
): Promise<Page> {
	const page = await newPage();
	await page.goto(link);
	await page.getByRole('button', { name: 'Join Event' }).click();

	await expect(page.getByRole('heading', { name: 'Who are you?' })).toBeVisible();
	await page.getByRole('button', { name, exact: true }).click();
	await expect(page).toHaveURL(/\/event\//);
	return page;
}

/** On the event's page: posts a bring list in the chat from the + menu. */
export async function postBringList(page: Page, items: string[], title?: string) {
	await page.getByRole('button', { name: 'Add to the chat' }).click();
	await page.getByRole('menuitem', { name: 'Bring list' }).click();
	const sheet = page.getByRole('dialog', { name: 'Bring list' });
	if (title) await sheet.getByLabel('Title (optional)').fill(title);
	for (const [i, item] of items.entries()) {
		// The sheet starts with two empty items.
		if (i >= 2) await sheet.getByRole('button', { name: 'Add an item' }).click();
		await sheet.getByRole('textbox', { name: `Item ${i + 1}` }).fill(item);
	}
	await sheet.getByRole('button', { name: 'Post list' }).click();
	await expect(sheet).toBeHidden();
}

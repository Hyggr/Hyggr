// Steps the end-to-end tests share. They go through the app like a person
// would, so a test reads as the flow it checks.
import { test as base, expect, type BrowserContext, type Page } from '@playwright/test';

/**
 * Playwright's `test`, plus `newPage`: opens a page in a browser of its own,
 * for a second person in the test. Its context gets the same settings as the
 * test's own page (the phone, language and timezone in the config), which
 * `browser.newContext()` alone wouldn't give it, and is closed after the test.
 */
export const test = base.extend<{ newPage: () => Promise<Page> }>({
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
		await use(async () => {
			const context = await browser.newContext({
				baseURL,
				locale,
				timezoneId,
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
	await page.getByLabel('Password', { exact: true }).fill('correct horse battery');
	await page.getByRole('button', { name: 'Register', exact: true }).click();
	await expect(page.getByRole('heading', { name: 'Plan Your Events' })).toBeVisible();
	// The username is the name to begin with; a name with spaces is set afterwards.
	await page.goto('/account');
	await page.getByRole('textbox', { name: 'Display name' }).fill(displayName);
	await page.getByRole('button', { name: 'Save name' }).click();
	await expect(page.getByText('Name saved.')).toBeVisible();
	await page.goto('/home');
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

/** The event page's title. */
export function eventTitle(page: Page, title: string) {
	return page.getByRole('heading', { name: title, exact: true });
}

/**
 * Shows the event's summary rather than its chat: who's coming, the invite
 * link, the edit button. Before joining there is no chat to switch from.
 */
export async function openDetails(page: Page, title: string) {
	await expect(eventTitle(page, title)).toBeAttached();
	const tab = page.getByRole('tablist', { name: 'Event page' }).getByRole('tab', { name: 'Event' });
	if (await tab.count()) {
		await tab.click();
		await expect(tab).toHaveAttribute('aria-selected', 'true');
	}
}

/** As someone in the event, on the event's page: returns the event's invite link. */
export async function inviteLink(page: Page, title: string): Promise<string> {
	await openDetails(page, title);
	const link = page.getByRole('textbox', { name: 'Invite link' });
	await expect(link).toHaveValue(/\/invitation\?token=/);
	return link.inputValue();
}

/**
 * In a browser of their own (nobody signed in, opened with the `newPage`
 * fixture), opens the invite link, joins and enters `name`. Returns the
 * participant's page, on the event's page.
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
	await page.getByLabel('Your name').fill(name);
	await page.getByRole('button', { name: 'Join', exact: true }).click();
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

/** A person in the event's guest list. */
export function guestListEntry(page: Page, name: string) {
	return page.getByRole('listitem').filter({ hasText: name });
}

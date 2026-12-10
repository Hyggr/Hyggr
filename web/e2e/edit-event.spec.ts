// The organiser changes the event's details after creating it.
import { expect, type Page } from '@playwright/test';
import {
	acceptInvite,
	test,
	createEvent,
	eventTitle,
	inviteLink,
	openDetails,
	register,
	unique
} from './helpers.ts';

test('the organiser can edit the event details', async ({ page, newPage }) => {
	// Saving several times may wait for Synapse's rate limit (see saveTimeout).
	test.slow();
	await register(page, 'Olivia Organiser');
	const title = unique('Picnic ');
	await createEvent(page, { title, location: 'The park' });
	const link = await inviteLink(page, title);

	const newTitle = unique('Indoor picnic ');
	await page.getByRole('button', { name: 'Edit event' }).click();
	const dialog = page.getByRole('dialog', { name: 'Edit event' });
	await dialog.getByLabel("What's happening?").fill(newTitle);
	await dialog.getByLabel('Date').fill('2030-06-21');
	await dialog.getByLabel('Time').fill('12:30');
	await dialog.getByLabel('Where?').fill('The living room');
	await dialog.getByLabel('Description').fill('Rain forecast, so inside.');
	await dialog.getByRole('button', { name: 'Save changes' }).click();
	await expect(dialog).toBeHidden();

	// By now Synapse's limit on events per user may make a save wait a few
	// seconds per event (see whenAllowed in updateDetails).
	const saveTimeout = 30_000;

	// The chat announces it, and fixing it straight after edits that line
	// instead of adding another (edits aren't pushed).
	const changeLines = page.getByRole('listitem').filter({ hasText: 'You changed the date' });
	await expect(changeLines).toContainText('and the place to The living room');
	await page.getByRole('button', { name: 'Edit event' }).click();
	await dialog.getByLabel('Where?').fill('The kitchen');
	await dialog.getByRole('button', { name: 'Save changes' }).click();
	await expect(dialog).toBeHidden({ timeout: saveTimeout });
	await expect(changeLines).toContainText('and the place to The kitchen');
	await expect(changeLines).toHaveCount(1);

	// Once someone has written since, the next change gets a line of its own.
	await page.getByRole('textbox', { name: 'Message' }).fill('Bring slippers.');
	await page.keyboard.press('Enter');
	await expect(page.getByText('Bring slippers.')).toBeVisible();
	await page.getByRole('button', { name: 'Edit event' }).click();
	await dialog.getByLabel('Where?').fill('The kitchen table');
	await dialog.getByRole('button', { name: 'Save changes' }).click();
	await expect(dialog).toBeHidden({ timeout: saveTimeout });
	await expect(page.getByText('You changed the place to The kitchen table')).toBeVisible();
	await expect(changeLines).toHaveCount(1);

	const expectChanged = async (p: Page) => {
		await expect(eventTitle(p, newTitle)).toBeVisible();
		await expect(p.getByText(/^\s*Fri,? 21 June.*12:30\s*$/)).toBeVisible();
		await expect(p.getByText('The kitchen table', { exact: true })).toBeVisible();
	};
	await expectChanged(page);
	await expect(page.getByText('Rain forecast, so inside.')).toBeVisible();

	// It's saved in the room, not just on this page.
	await page.reload();
	await expectChanged(page);

	// Participants see the new details too, but may not edit them.
	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	await expectChanged(guest);
	await expect(guest.getByText(/Olivia Organiser\s+changed the date/)).toBeVisible();
	await openDetails(guest, newTitle);
	await expect(guest.getByText('Rain forecast, so inside.')).toBeVisible();
	await expect(guest.getByRole('button', { name: 'Edit event' })).toHaveCount(0);
});

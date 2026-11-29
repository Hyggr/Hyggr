// The organiser changes the event's details after creating it.
import { expect, type Page } from '@playwright/test';
import {
	acceptInvite,
	test,
	createEvent,
	eventTitle,
	inviteParticipant,
	openDetails,
	register,
	unique
} from './helpers.ts';

test('the organiser can edit the event details', async ({ page, newPage }) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Picnic ');
	await createEvent(page, { title, location: 'The park' });
	const link = await inviteParticipant(page, title, 'Gus Guest');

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

	const expectChanged = async (p: Page) => {
		await expect(eventTitle(p, newTitle)).toBeVisible();
		await expect(p.getByText(/Fri,? 21 June.*12:30/)).toBeVisible();
		await expect(p.getByText('The living room')).toBeVisible();
	};
	await expectChanged(page);
	await expect(page.getByText('Rain forecast, so inside.')).toBeVisible();

	// It's saved in the room, not just on this page.
	await page.reload();
	await expectChanged(page);

	// Participants see the new details too, but may not edit them.
	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	await expectChanged(guest);
	await openDetails(guest, newTitle);
	await expect(guest.getByText('Rain forecast, so inside.')).toBeVisible();
	await expect(guest.getByRole('button', { name: 'Edit event' })).toHaveCount(0);
});

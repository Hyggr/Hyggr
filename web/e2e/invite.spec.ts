// The organiser shares the invite link with a friend, who opens it and joins
// the event with their own name.
import { expect } from '@playwright/test';
import {
	acceptInvite,
	test,
	createEvent,
	inviteLink,
	openDetails,
	register,
	guestListEntry,
	unique
} from './helpers.ts';

test('an invited person can accept the invite and get into the event', async ({
	page,
	newPage
}) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Board games ');
	await createEvent(page, { title });
	const link = await inviteLink(page, title);

	// The friend opens the link in their own browser, without an account.
	const guest = await acceptInvite(newPage, link, 'Gus Guest');

	// Only those in the event see its chat.
	await expect(guest.getByRole('textbox', { name: 'Message' })).toBeVisible();
	await openDetails(guest, title);
	await expect(guestListEntry(guest, 'Gus Guest').getByText('You', { exact: true })).toBeVisible();
	await expect(
		guestListEntry(guest, 'Olivia Organiser').getByRole('img', { name: 'Organiser' })
	).toBeVisible();
	// The organiser's open page shows him without reloading.
	await expect(page.getByText('Gus Guest', { exact: false })).toBeVisible();
});

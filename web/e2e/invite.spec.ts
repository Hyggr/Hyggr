// The organiser invites a friend, who opens the link and joins the event.
import { expect } from '@playwright/test';
import {
	acceptInvite,
	test,
	createEvent,
	inviteParticipant,
	openDetails,
	register,
	unique
} from './helpers.ts';

test('an invited person can accept the invite and get into the event', async ({
	page,
	newPage
}) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Board games ');
	await createEvent(page, { title });
	const link = await inviteParticipant(page, title, 'Gus Guest');

	// The friend opens the link in their own browser, without an account.
	const guest = await acceptInvite(newPage, link, 'Gus Guest');

	// Only those in the event see its chat.
	await expect(guest.getByRole('textbox', { name: 'Message' })).toBeVisible();
	await openDetails(guest, title);
	await expect(guest.getByText('Gus Guest (You)')).toBeVisible();
	await expect(guest.getByText('Olivia Organiser (organiser)')).toBeVisible();
});

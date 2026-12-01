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

test('someone not on the participant list can join with their own name', async ({
	page,
	newPage
}) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Picnic ');
	await createEvent(page, { title });
	const link = await inviteParticipant(page, title, 'Gus Guest');

	const friend = await newPage();
	await friend.goto(link);
	await friend.getByRole('button', { name: 'Join Event' }).click();
	await friend.getByLabel('Not on the list? Enter your name').fill('Nora Newcomer');
	await friend.getByRole('button', { name: 'Join', exact: true }).click();

	await expect(friend).toHaveURL(/\/event\//);
	await openDetails(friend, title);
	await expect(friend.getByText('Nora Newcomer (You)')).toBeVisible();

	// The organiser's open page shows her without reloading.
	await expect(page.getByText('Nora Newcomer', { exact: false })).toBeVisible();
});

test('someone signed in claims their name on the list with their own account', async ({
	page,
	newPage
}) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Quiz night ');
	await createEvent(page, { title });
	const link = await inviteParticipant(page, title, 'Alfred P.');

	const friend = await newPage();
	await register(friend, 'Alfred');
	await friend.goto(link);
	await friend.getByRole('button', { name: 'Join Event' }).click();
	await friend.getByRole('button', { name: 'Alfred P.' }).click();

	await expect(friend).toHaveURL(/\/event\//);
	await openDetails(friend, title);
	await expect(friend.getByText('Alfred P. (You)')).toBeVisible();
	// The organiser sees one person for the name, not a second account.
	await expect(page.getByRole('heading', { name: 'Guest list (2)' })).toBeVisible();
	// The chat calls him by that name too.
	await friend.getByRole('textbox', { name: 'Message' }).fill('Hi all');
	await friend.getByRole('button', { name: 'Send' }).click();
	await expect(
		page.getByRole('list', { name: 'Messages' }).getByText('Alfred P.', { exact: true })
	).toBeVisible();

	// Opening the link again goes straight to the event.
	await friend.goto(link);
	await expect(friend).toHaveURL(/\/event\//);
});

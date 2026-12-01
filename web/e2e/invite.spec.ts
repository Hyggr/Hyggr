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

test('someone signed in joins with their own account in one press', async ({ page, newPage }) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Quiz night ');
	await createEvent(page, { title });
	const link = await inviteParticipant(page, title, 'Gus Guest');

	const friend = await newPage();
	await register(friend, 'Sam Signed-in');
	await friend.goto(link);
	await friend.getByRole('button', { name: 'Join Event' }).click();

	await expect(friend).toHaveURL(/\/event\//);
	// On the guest list before answering, for the organiser too.
	await openDetails(friend, title);
	await expect(friend.getByText('Sam Signed-in (You)')).toBeVisible();
	await expect(page.getByText('Sam Signed-in', { exact: false })).toBeVisible();

	// Opening the link again goes straight to the event.
	await friend.goto(link);
	await expect(friend).toHaveURL(/\/event\//);
});

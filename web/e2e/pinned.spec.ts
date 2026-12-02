// The organiser pins a bring list; a guest uses it from the pinned messages,
// opened with the pin button in the chat's corner (the default layout).
import { expect } from '@playwright/test';
import {
	acceptInvite,
	test,
	createEvent,
	inviteParticipant,
	postBringList,
	register,
	unique
} from './helpers.ts';

test('a pinned bring list works from the pinned messages', async ({ page, newPage }) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Movie night ');
	await createEvent(page, { title });
	const link = await inviteParticipant(page, title, 'Gus Guest');

	// Post a bring list in the chat and pin it.
	await page.getByRole('tab', { name: 'Chat' }).click();
	await postBringList(page, ['Chips', 'Soda'], 'Snacks');

	const list = page.getByRole('group', { name: 'Message from Olivia Organiser' });
	await expect(list.getByText('0 of 2 taken')).toBeVisible();
	// What a long press or a right click opens.
	await list.dispatchEvent('contextmenu');
	await page.getByRole('menuitem', { name: 'Pin message' }).click();
	// Your own pin isn't new to you: no dot.
	await expect(page.getByRole('button', { name: 'Pinned (1)', exact: true })).toBeVisible();

	// The guest sees a dot on the pin button and claims an item there.
	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	await guest.getByRole('tab', { name: 'Chat' }).click();
	await guest.getByRole('button', { name: 'Pinned (1) (new pins)' }).click();
	const pinned = guest.getByRole('dialog', { name: 'Pinned (1)' });
	await pinned.getByRole('button', { name: "I'll bring it" }).first().click();
	await expect(pinned.getByText('You bring it')).toBeVisible();
	await expect(pinned.getByText('1 of 2 taken')).toBeVisible();

	// Jump to message closes them and shows it in the chat, where the claim shows too.
	await pinned.getByRole('button', { name: 'Jump to message' }).click();
	await expect(pinned).toBeHidden();
	// Seen now: no dot.
	await expect(guest.getByRole('button', { name: 'Pinned (1)', exact: true })).toBeVisible();
	const inChat = guest.getByRole('group', { name: 'Message from Olivia Organiser' });
	await expect(inChat.getByText('You bring it')).toBeVisible();

	// The organiser sees the claim in the chat.
	await expect(list.getByText('Gus Guest')).toBeVisible();
});

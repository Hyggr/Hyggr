// The organiser pins a bring list; a guest uses it from the pinned messages,
// under "Decided" on the event page.
import { expect } from '@playwright/test';
import {
	acceptInvite,
	test,
	createEvent,
	inviteLink,
	postBringList,
	register,
	unique
} from './helpers.ts';

test('a pinned bring list works from the pinned messages', async ({ page, newPage }) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Movie night ');
	await createEvent(page, { title });
	const link = await inviteLink(page, title);

	// Post a bring list in the chat and pin it.
	await page.getByRole('tab', { name: 'Chat' }).click();
	await postBringList(page, ['Chips', 'Soda'], 'Snacks');

	const list = page.getByRole('group', { name: 'Message from Olivia Organiser' });
	await expect(list.getByText('0 of 2 taken')).toBeVisible();
	// What a long press or a right click opens.
	await list.dispatchEvent('contextmenu');
	await page.getByRole('menuitem', { name: 'Pin message' }).click();
	await expect(page.getByText('Pinned', { exact: true })).toBeVisible();

	// The guest claims an item from the pinned messages on the event page.
	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	const pinned = guest.getByRole('list', { name: 'Pinned messages' });
	await pinned.getByRole('button', { name: "I'll bring this" }).first().click();
	await expect(pinned.getByText("You're bringing it")).toBeVisible();
	await expect(pinned.getByText('1 of 2 taken')).toBeVisible();

	// Jump to message shows it in the chat, where the claim shows too.
	await pinned.getByRole('button', { name: 'Jump to message' }).click();
	const inChat = guest.getByRole('group', { name: 'Message from Olivia Organiser' });
	await expect(inChat.getByText("You're bringing it")).toBeVisible();

	// The organiser sees the claim in the chat.
	await expect(list.getByText('Gus Guest')).toBeVisible();
});

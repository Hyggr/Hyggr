// The organiser pins a bring list; a guest uses it from the chat's Pinned tab.
import { expect } from '@playwright/test';
import { acceptInvite, test, createEvent, inviteParticipant, register, unique } from './helpers.ts';

test('a pinned bring list works on the Pinned tab', async ({ page, newPage }) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Movie night ');
	await createEvent(page, { title });
	const link = await inviteParticipant(page, title, 'Gus Guest');

	// Post a bring list and pin it.
	await page.getByRole('button', { name: 'Add to the chat' }).click();
	await page.getByRole('menuitem', { name: 'Bring list' }).click();
	const sheet = page.getByRole('dialog', { name: 'Bring list' });
	await sheet.getByLabel('Title (optional)').fill('Snacks');
	await sheet.getByRole('textbox', { name: 'Item 1' }).fill('Chips');
	await sheet.getByRole('textbox', { name: 'Item 2' }).fill('Soda');
	await sheet.getByRole('button', { name: 'Post list' }).click();
	await expect(sheet).toBeHidden();

	const list = page.getByRole('group', { name: 'Message from Olivia Organiser' });
	await expect(list.getByText('0 of 2 taken')).toBeVisible();
	// What a long press or a right click opens.
	await list.dispatchEvent('contextmenu');
	await page.getByRole('menuitem', { name: 'Pin message' }).click();
	// Your own pin isn't new to you: no dot.
	await expect(page.getByRole('tab', { name: 'Pinned (1)', exact: true })).toBeVisible();

	// The guest sees a dot on the Pinned tab and claims an item there.
	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	const pinnedTab = guest.getByRole('tab', { name: 'Pinned (1) (new pins)' });
	await pinnedTab.click();
	await expect(guest.getByRole('tab', { name: 'Pinned (1)', exact: true })).toHaveAttribute(
		'aria-selected',
		'true'
	);
	const pinned = guest.locator('#event-chat-panel-pinned');
	await expect(guest.getByRole('textbox', { name: 'Message' })).toBeHidden();
	await pinned.getByRole('button', { name: "I'll bring it" }).first().click();
	await expect(pinned.getByText('You bring it')).toBeVisible();
	await expect(pinned.getByText('1 of 2 taken')).toBeVisible();

	// Jump to message goes back to the chat, where the claim shows too.
	await pinned.getByRole('button', { name: 'Jump to message' }).click();
	await expect(guest.getByRole('tab', { name: 'Chat' })).toHaveAttribute('aria-selected', 'true');
	const inChat = guest.getByRole('group', { name: 'Message from Olivia Organiser' });
	await expect(inChat.getByText('You bring it')).toBeVisible();

	// The organiser sees the claim in the chat.
	await expect(list.getByText('Gus Guest')).toBeVisible();
});

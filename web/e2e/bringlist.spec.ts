// A guest adds and removes items on the organiser's bring list after it's posted.
import { expect } from '@playwright/test';
import { acceptInvite, test, createEvent, inviteParticipant, register, unique } from './helpers.ts';

test('participants can add and remove items on a posted bring list', async ({ page, newPage }) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Picnic ');
	await createEvent(page, { title });
	const link = await inviteParticipant(page, title, 'Gus Guest');

	await page.getByRole('button', { name: 'Add to the chat' }).click();
	await page.getByRole('menuitem', { name: 'Bring list' }).click();
	const sheet = page.getByRole('dialog', { name: 'Bring list' });
	await sheet.getByRole('textbox', { name: 'Item 1' }).fill('Chips');
	await sheet.getByRole('textbox', { name: 'Item 2' }).fill('Soda');
	await sheet.getByRole('button', { name: 'Post list' }).click();
	await expect(sheet).toBeHidden();

	const list = page.getByRole('group', { name: 'Message from Olivia Organiser' });
	await expect(list.getByText('0 of 2 taken')).toBeVisible();

	// The guest adds an item, can't add one that's already there, and claims the new one.
	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	const guestList = guest.getByRole('group', { name: 'Message from Olivia Organiser' });
	await guestList.getByRole('button', { name: 'Add item' }).click();
	const field = guestList.getByRole('textbox', { name: 'New item' });
	await expect(field).toBeFocused();
	await field.fill('Napkins');
	await field.press('Enter');
	await expect(guestList.getByText('Napkins')).toBeVisible();
	await expect(guestList.getByText('0 of 3 taken')).toBeVisible();
	// The field stays open and empty for the next one.
	await expect(field).toHaveValue('');

	await field.fill('chips');
	await guestList.getByRole('button', { name: 'Add', exact: true }).click();
	await expect(guestList.getByRole('alert')).toHaveText('That’s already on the list.');
	await guestList.getByRole('button', { name: 'Done' }).click();
	await expect(field).toBeHidden();

	await guestList
		.getByRole('listitem')
		.filter({ hasText: 'Napkins' })
		.getByRole('button', { name: "I'll bring it" })
		.click();
	await expect(guestList.getByText('1 of 3 taken')).toBeVisible();

	// The guest can remove an item they added, but not the organiser's.
	await expect(guestList.getByRole('button', { name: 'Remove Chips' })).toHaveCount(0);
	await guestList.getByRole('button', { name: 'Add item' }).click();
	await field.fill('Plates');
	await field.press('Enter');
	await guestList.getByRole('button', { name: 'Remove Plates' }).click();
	await expect(guestList.getByText('Plates')).toBeHidden();

	// The organiser sees the new item and who brings it. They can remove
	// their own items, but not one someone else is bringing.
	const napkins = list.getByRole('listitem').filter({ hasText: 'Napkins' });
	await expect(napkins.getByText('Gus Guest')).toBeVisible();
	await expect(list.getByText('1 of 3 taken')).toBeVisible();
	await expect(list.getByRole('button', { name: 'Remove Napkins' })).toHaveCount(0);
	await list.getByRole('button', { name: 'Remove Soda' }).click();
	await expect(list.getByText('Soda')).toBeHidden();
	await expect(list.getByText('1 of 2 taken')).toBeVisible();
	await expect(guestList.getByText('1 of 2 taken')).toBeVisible();
});

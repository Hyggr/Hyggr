// People mark when they're free, and the organiser makes the best time the event's date.
import { expect, type Page } from '@playwright/test';
import { acceptInvite, test, createEvent, inviteParticipant, register, unique } from './helpers.ts';

/** On the event's page: asks when people are free, from the + menu. */
async function askWhenFree(
	page: Page,
	options: { kind: 'Whole days' | 'Times'; from: string; to: string }
) {
	await page.getByRole('button', { name: 'Add to the chat' }).click();
	await page.getByRole('menuitem', { name: 'When are you free?' }).click();
	const sheet = page.getByRole('dialog', { name: 'When are you free?' });
	await sheet.getByRole('tab', { name: options.kind }).click();
	await sheet.getByLabel('First day').fill(options.from);
	await sheet.getByLabel('Last day').fill(options.to);
	return sheet;
}

const card = (page: Page) => page.getByRole('group', { name: 'Message from Olivia Organiser' });

/** Marks the days or times you can make, then saves. */
async function markWhenFree(page: Page, slots: string[]) {
	await card(page).getByRole('button', { name: "Mark when you're free" }).click();
	const sheet = page.getByRole('dialog', { name: "Mark when you're free" });
	for (const slot of slots) await sheet.getByRole('button', { name: slot }).click();
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet).toBeHidden();
}

test('people mark the days they can make, and the organiser picks one', async ({
	page,
	newPage
}) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Dinner ');
	await createEvent(page, { title });
	const link = await inviteParticipant(page, title, 'Gus Guest');

	const sheet = await askWhenFree(page, {
		kind: 'Whole days',
		from: '2030-06-20',
		to: '2030-06-23'
	});
	await sheet.getByRole('button', { name: 'Ask' }).click();
	await expect(sheet).toBeHidden();

	await markWhenFree(page, ['Thu 20 Jun', 'Fri 21 Jun']);
	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	await markWhenFree(guest, ['Fri 21 Jun', 'Sun 23 Jun']);

	const mine = card(page);
	await expect(mine.getByText('Everyone (2) can make')).toBeVisible();
	await mine.getByRole('button', { name: 'Use this time' }).click();
	await mine.getByLabel('What time does it start?').fill('19:00');
	await mine.getByRole('button', { name: 'Set the date' }).click();
	await expect(guest.getByText(/Fri,? 21 June.*19:00/)).toBeVisible();
});

test('people paint the times they can make', async ({ page }) => {
	await register(page, 'Olivia Organiser');
	await createEvent(page, { title: unique('Games ') });

	const sheet = await askWhenFree(page, { kind: 'Times', from: '2030-06-20', to: '2030-06-21' });
	await sheet.getByLabel('From').fill('18:00');
	await sheet.getByLabel('To').fill('20:00');
	await sheet.getByRole('button', { name: 'Ask' }).click();
	await expect(sheet).toBeHidden();

	// Drag down Thursday from 18:00 to 20:00.
	await card(page).getByRole('button', { name: "Mark when you're free" }).click();
	const answer = page.getByRole('dialog', { name: "Mark when you're free" });
	await answer.getByRole('button', { name: 'Thu 20 Jun, 18:00–19:00' }).hover();
	await page.mouse.down();
	await answer.getByRole('button', { name: 'Thu 20 Jun, 19:00–20:00' }).hover();
	await page.mouse.up();
	await answer.getByRole('button', { name: 'Save' }).click();
	await expect(card(page).getByText('Thu 20 Jun, 18:00–20:00')).toBeVisible();
});

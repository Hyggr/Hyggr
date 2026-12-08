// People mark when they're free, and the organiser makes the best time the event's date.
import { expect, type Page } from '@playwright/test';
import { acceptInvite, test, createEvent, inviteLink, register, unique } from './helpers.ts';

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

/** Taps the days you can make in the card, like voting in a poll. */
async function tapDays(page: Page, days: string[]) {
	for (const day of days) {
		const toggle = card(page).getByRole('button', { name: new RegExp(`^${day}:`) });
		await toggle.click();
		await expect(toggle).toHaveAttribute('aria-pressed', 'true');
	}
}

test('people mark the days they can make, and the organiser picks one', async ({
	page,
	newPage
}) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Dinner ');
	await createEvent(page, { title });
	const link = await inviteLink(page, title);

	const sheet = await askWhenFree(page, {
		kind: 'Whole days',
		from: '2030-06-20',
		to: '2030-06-23'
	});
	await sheet.getByRole('button', { name: 'Ask' }).click();
	await expect(sheet).toBeHidden();

	await tapDays(page, ['Thu 20 Jun', 'Fri 21 Jun']);
	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	// Clearing your only day takes the answer back.
	await tapDays(guest, ['Sat 22 Jun']);
	await expect(card(page).getByRole('button', { name: 'Sat 22 Jun: 1 of 2 free' })).toBeVisible();
	await card(guest)
		.getByRole('button', { name: /^Sat 22 Jun:/ })
		.click();
	await expect(card(guest)).toContainText('Waiting for you');
	await expect(card(page)).toContainText('Waiting for Gus Guest');
	await tapDays(guest, ['Fri 21 Jun', 'Sun 23 Jun']);

	const mine = card(page);
	await expect(mine.getByRole('button', { name: 'Fri 21 Jun: 2 of 2 free' })).toBeVisible();
	await mine.getByRole('button', { name: 'Who can make Fri 21 Jun' }).click();
	await mine.getByRole('button', { name: 'Use this time' }).click();
	await expect(mine.getByRole('button', { name: 'Set the date' })).toBeDisabled();
	await mine.getByLabel('What time does it start?').fill('19:00');
	await mine.getByRole('button', { name: 'Set the date' }).click();
	await expect(guest.getByText(/Fri,? 21 June.*19:00/)).toBeVisible();
});

test('people paint the times they can make, and the organiser changes the times', async ({
	page
}) => {
	await register(page, 'Olivia Organiser');
	await createEvent(page, { title: unique('Games ') });

	const sheet = await askWhenFree(page, { kind: 'Times', from: '2030-06-20', to: '2030-06-21' });
	await sheet.getByLabel('From').selectOption('18:00');
	await sheet.getByLabel('To').selectOption('20:00');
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
	const mine = card(page);
	await expect(
		mine.getByRole('button', { name: 'Thu 20 Jun, 19:00–20:00: 1 of 1 free' })
	).toBeVisible();

	// An hour later: the answer stays on the times that are still there.
	await mine.getByRole('button', { name: 'Change the days and times' }).click();
	const change = page.getByRole('dialog', { name: 'Change the days and times' });
	await change.getByLabel('To').selectOption('21:00');
	await change.getByRole('button', { name: 'Save' }).click();
	await expect(change).toBeHidden();
	await expect(
		mine.getByRole('button', { name: 'Thu 20 Jun, 20:00–21:00: 0 of 1 free' })
	).toBeVisible();
	await expect(
		mine.getByRole('button', { name: 'Thu 20 Jun, 19:00–20:00: 1 of 1 free' })
	).toBeVisible();
});

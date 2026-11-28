// People mark when they're free, and the organiser makes the best time the event's date.
import { expect, type Page } from '@playwright/test';
import { acceptInvite, test, createEvent, inviteParticipant, register, unique } from './helpers.ts';

/** On the event's page: asks when people are free, from the + menu. */
async function askWhenFree(
	page: Page,
	options: { kind: 'Whole days' | 'Times'; from: string; to: string; skip?: string[] }
) {
	await page.getByRole('button', { name: 'Add to the chat' }).click();
	await page.getByRole('menuitem', { name: 'When are you free?' }).click();
	const sheet = page.getByRole('dialog', { name: 'When are you free?' });
	await sheet.getByRole('tab', { name: options.kind }).click();
	await sheet.getByLabel('First day').fill(options.from);
	await sheet.getByLabel('Last day').fill(options.to);
	for (const day of options.skip ?? []) await sheet.getByRole('button', { name: day }).click();
	return sheet;
}

const card = (page: Page) => page.getByRole('group', { name: 'Message from Olivia Organiser' });

test('people mark the days they can make, and the organiser picks one', async ({
	page,
	newPage
}) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Dinner ');
	await createEvent(page, { title });
	const link = await inviteParticipant(page, title, 'Gus Guest');

	// Thursday to Sunday, without Saturday.
	const sheet = await askWhenFree(page, {
		kind: 'Whole days',
		from: '2030-06-20',
		to: '2030-06-23',
		skip: ['Sat 22 Jun']
	});
	await expect(sheet.getByText('Days (3)')).toBeVisible();
	await sheet.getByRole('button', { name: 'Ask' }).click();
	await expect(sheet).toBeHidden();

	const mine = card(page);
	await expect(mine.getByText('Nobody has answered yet.')).toBeVisible();
	await expect(mine.getByText('0 have answered · Waiting for you, Gus Guest')).toBeVisible();
	await expect(mine.getByRole('button', { name: 'Sat 22 Jun' })).toHaveCount(0);

	await mine.getByRole('button', { name: "Mark when you're free" }).click();
	await mine.getByRole('button', { name: 'Thu 20 Jun' }).click();
	await mine.getByRole('button', { name: 'Fri 21 Jun' }).click();
	await mine.getByRole('button', { name: 'Save' }).click();
	await expect(mine.getByText('Best time so far')).toBeVisible();
	await expect(mine.getByText('1 has answered · Waiting for Gus Guest')).toBeVisible();

	// The guest can make Friday and Sunday: Friday works for everyone.
	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	const theirs = card(guest);
	await theirs.getByRole('button', { name: "Mark when you're free" }).click();
	await theirs.getByRole('button', { name: 'Fri 21 Jun' }).click();
	await theirs.getByRole('button', { name: 'Sun 23 Jun' }).click();
	await theirs.getByRole('button', { name: 'Save' }).click();
	await expect(theirs.getByText('Everyone (2) can make')).toBeVisible();
	await expect(
		theirs.getByRole('listitem').filter({ hasText: 'Olivia Organiser, You' })
	).toHaveText(/Fri 21 Jun/);
	await expect(theirs.getByRole('button', { name: 'Change your answer' })).toBeVisible();
	// Only organisers can set the date.
	await expect(theirs.getByRole('button', { name: 'Use this time' })).toHaveCount(0);

	// Who can make a day.
	await expect(mine.getByText('2 have answered')).toBeVisible();
	await mine.getByRole('button', { name: 'Thu 20 Jun: 1 of 2 free' }).click();
	await expect(mine.getByText("Can't: Gus Guest")).toBeVisible();

	// The organiser makes Friday the event's date.
	await mine.getByRole('button', { name: 'Use this time' }).click();
	await mine.getByLabel('What time does it start?').fill('19:00');
	await mine.getByRole('button', { name: 'Set the date' }).click();
	await expect(mine.getByText("The event's date")).toBeVisible();
	await expect(guest.getByText(/Fri,? 21 June.*19:00/)).toBeVisible();
});

test('people paint the times they can make', async ({ page, newPage }) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Games ');
	await createEvent(page, { title });
	const link = await inviteParticipant(page, title, 'Gus Guest');

	const sheet = await askWhenFree(page, { kind: 'Times', from: '2030-06-20', to: '2030-06-21' });
	await sheet.getByLabel('From').fill('18:00');
	await sheet.getByLabel('To').fill('20:00');
	await sheet.getByRole('button', { name: 'Ask' }).click();
	await expect(sheet).toBeHidden();

	// The organiser drags down Thursday from 18:00 to 20:00.
	const mine = card(page);
	await mine.getByRole('button', { name: "Mark when you're free" }).click();
	await mine.getByRole('button', { name: 'Thu 20 Jun, 18:00–18:30' }).hover();
	await page.mouse.down();
	await mine.getByRole('button', { name: 'Thu 20 Jun, 19:30–20:00' }).hover();
	await page.mouse.up();
	for (const slot of ['18:00–18:30', '18:30–19:00', '19:00–19:30', '19:30–20:00']) {
		await expect(mine.getByRole('button', { name: `Thu 20 Jun, ${slot}` })).toHaveAttribute(
			'aria-pressed',
			'true'
		);
	}
	await mine.getByRole('button', { name: 'Save' }).click();

	// The guest can only make 19:00 to 20:00.
	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	const theirs = card(guest);
	await theirs.getByRole('button', { name: "Mark when you're free" }).click();
	await theirs.getByRole('button', { name: 'Thu 20 Jun, 19:00–19:30' }).click();
	await theirs.getByRole('button', { name: 'Thu 20 Jun, 19:30–20:00' }).click();
	await theirs.getByRole('button', { name: 'Save' }).click();
	await expect(theirs.getByText('Everyone (2) can make')).toBeVisible();
	await expect(theirs.getByText('Thu 20 Jun, 19:00–20:00')).toBeVisible();

	await mine.getByRole('button', { name: 'Use this time' }).click();
	await mine.getByRole('button', { name: 'Set the date' }).click();
	await expect(mine.getByText("The event's date")).toBeVisible();
	await expect(guest.getByText(/Thu,? 20 June.*19:00/)).toBeVisible();
});

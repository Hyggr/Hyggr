// A new user signs up and organises their first event.
import { expect, test } from '@playwright/test';
import { createEvent, register, unique } from './helpers.ts';

test('a new user can register and create an event', async ({ page }) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Movie night ');

	await createEvent(page, {
		title,
		date: '2030-12-24',
		time: '19:00',
		location: 'A.C. Meyers Vænge 15',
		description: 'Bring snacks.'
	});

	// The page shows what was entered.
	await expect(page.getByText(/Tue,? 24 December.*19:00/)).toBeVisible();
	await expect(page.getByText('A.C. Meyers Vænge 15')).toBeVisible();

	// And the event is on the home page.
	await page.getByRole('button', { name: 'Back to home' }).click();
	await expect(page.getByRole('link', { name: title })).toBeVisible();
});

// A poll that allows more than one answer: you can pick several.
import { expect } from '@playwright/test';
import { test, createEvent, register, unique } from './helpers.ts';

test('in a multiple-choice poll you can pick more than one answer', async ({ page }) => {
	await register(page, 'Olivia Organiser');
	await createEvent(page, { title: unique('Movie night ') });

	await page.getByRole('button', { name: 'Add to the chat' }).click();
	await page.getByRole('menuitem', { name: 'Poll' }).click();
	const sheet = page.getByRole('dialog', { name: 'Create a poll' });
	await sheet.getByLabel('Question').fill('Which snacks?');
	await sheet.getByLabel('Answer 1').fill('Chips');
	await sheet.getByLabel('Answer 2').fill('Popcorn');
	await sheet.getByLabel('Allow more than one answer').check();
	await sheet.getByRole('button', { name: 'Create poll' }).click();
	await expect(sheet).toBeHidden();

	const poll = page
		.getByRole('list', { name: 'Messages' })
		.getByRole('listitem')
		.filter({ hasText: 'Which snacks?' });
	await poll.getByRole('button', { name: /^Chips/ }).click();
	await poll.getByRole('button', { name: /^Popcorn/ }).click();
	await expect(poll.getByRole('button', { name: /^Chips/ })).toHaveAttribute(
		'aria-pressed',
		'true'
	);
	await expect(poll.getByRole('button', { name: /^Popcorn/ })).toHaveAttribute(
		'aria-pressed',
		'true'
	);
	// Each answer has the one voter's vote, and it's one person, not two votes.
	await expect(poll.getByText('1 person voted')).toBeVisible();
	await expect(poll.getByRole('button', { name: 'Chips, 100% (1 vote)' })).toBeVisible();
});

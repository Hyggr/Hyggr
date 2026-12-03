// A poll that allows more than one answer: you can pick several, and who
// started it can add an answer after people have voted.
import { expect, type Page } from '@playwright/test';
import { acceptInvite, test, createEvent, inviteLink, register, unique } from './helpers.ts';

const pollIn = (page: Page) =>
	page
		.getByRole('list', { name: 'Messages' })
		.getByRole('listitem')
		.filter({ hasText: 'Which snacks?' });

test('a multiple-choice poll takes several answers, and its creator can add one', async ({
	page,
	newPage
}) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Movie night ');
	await createEvent(page, { title });
	const link = await inviteLink(page, title);

	await page.getByRole('button', { name: 'Add to the chat' }).click();
	await page.getByRole('menuitem', { name: 'Poll' }).click();
	const sheet = page.getByRole('dialog', { name: 'Create a poll' });
	await sheet.getByLabel('Question').fill('Which snacks?');
	await sheet.getByLabel('Answer 1').fill('Chips');
	await sheet.getByLabel('Answer 2').fill('Popcorn');
	await sheet.getByLabel('Allow more than one answer').check();
	await sheet.getByRole('button', { name: 'Create poll' }).click();
	await expect(sheet).toBeHidden();

	// The guest is in the chat already, to see the new answer arrive.
	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	const guestPoll = pollIn(guest);
	await expect(guestPoll).toBeVisible();

	const poll = pollIn(page);
	await poll.getByRole('button', { name: /^Chips/ }).click();
	await poll.getByRole('button', { name: /^Popcorn/ }).click();
	// Each answer has the one voter's vote, and it's one person, not two votes.
	await expect(poll.getByText('1 person voted')).toBeVisible();
	await expect(poll.getByRole('button', { name: 'Chips, 100% (1 vote)' })).toBeVisible();
	await expect(poll.getByRole('button', { name: 'Popcorn, 100% (1 vote)' })).toBeVisible();

	await poll.getByRole('button', { name: 'Add an answer' }).click();
	await poll.getByLabel('New answer').fill('Fruit');
	await poll.getByRole('button', { name: 'Add', exact: true }).click();
	await expect(poll.getByRole('button', { name: 'Fruit, 0% (0 votes)' })).toBeVisible();

	// The guest sees the new answer, also after reloading, and the votes from before it still count.
	await expect(guestPoll.getByRole('button', { name: 'Fruit, 0% (0 votes)' })).toBeVisible();
	await guest.reload();
	await expect(guestPoll.getByRole('button', { name: 'Fruit, 0% (0 votes)' })).toBeVisible();
	await expect(guestPoll.getByRole('button', { name: 'Chips, 100% (1 vote)' })).toBeVisible();
	await expect(guestPoll.getByRole('button', { name: 'Add an answer' })).toBeHidden();
	await expect(guest.getByRole('listitem').filter({ hasText: 'Which snacks?' })).toHaveCount(1);
});

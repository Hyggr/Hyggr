// A participant answers whether they're coming, and the organiser sees it.
import { expect } from '@playwright/test';
import {
	acceptInvite,
	test,
	createEvent,
	inviteLink,
	openDetails,
	register,
	unique
} from './helpers.ts';

test('a participant can RSVP, change their answer and take it back', async ({ page, newPage }) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Dinner ');
	await createEvent(page, { title });
	const link = await inviteLink(page, title);

	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	await openDetails(guest, title);
	const answers = guest.getByRole('group', { name: 'Your answer' });
	const going = answers.getByRole('button', { name: 'Going' });
	const maybe = answers.getByRole('button', { name: 'Maybe' });

	await going.click();
	await expect(going).toHaveAttribute('aria-pressed', 'true');
	const goingList = (p: typeof page) => p.getByRole('region', { name: /^Going/ });
	await expect(goingList(guest).getByText('Gus Guest (You)')).toBeVisible();
	// The organiser's page follows the room.
	await expect(goingList(page).getByText('Gus Guest')).toBeVisible();

	await maybe.click();
	await expect(maybe).toHaveAttribute('aria-pressed', 'true');
	await expect(going).toHaveAttribute('aria-pressed', 'false');
	const maybeList = (p: typeof page) => p.getByRole('region', { name: /^Maybe/ });
	await expect(maybeList(page).getByText('Gus Guest')).toBeVisible();

	// The answer is kept after a reload.
	await guest.reload();
	await openDetails(guest, title);
	await expect(maybeList(guest).getByText('Gus Guest (You)')).toBeVisible();

	// Tapping the answer again takes it back.
	await maybe.click();
	await expect(maybe).toHaveAttribute('aria-pressed', 'false');
	await expect(
		page.getByRole('region', { name: /^No answer yet/ }).getByText('Gus Guest')
	).toBeVisible();
});

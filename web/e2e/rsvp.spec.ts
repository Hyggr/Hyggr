// A participant answers whether they're coming, and the organiser sees it.
import { expect } from '@playwright/test';
import {
	acceptInvite,
	test,
	createEvent,
	inviteParticipant,
	openDetails,
	register,
	unique
} from './helpers.ts';

test('a participant can RSVP and change their answer', async ({ page, newPage }) => {
	await register(page, 'Olivia Organiser');
	const title = unique('Dinner ');
	await createEvent(page, { title });
	const link = await inviteParticipant(page, title, 'Gus Guest');

	const guest = await acceptInvite(newPage, link, 'Gus Guest');
	await openDetails(guest, title);
	const answers = guest.getByRole('group', { name: 'Your answer' });
	const going = answers.getByRole('button', { name: 'Going' });
	const maybe = answers.getByRole('button', { name: 'Maybe' });

	await going.click();
	await expect(going).toHaveAttribute('aria-pressed', 'true');
	await expect(guest.getByText('Gus Guest (You) is Going')).toBeVisible();
	// The organiser's page follows the room.
	await expect(page.getByText('Gus Guest is Going')).toBeVisible();

	await maybe.click();
	await expect(maybe).toHaveAttribute('aria-pressed', 'true');
	await expect(going).toHaveAttribute('aria-pressed', 'false');
	await expect(page.getByText('Gus Guest is Maybe')).toBeVisible();

	// The answer is kept after a reload.
	await guest.reload();
	await openDetails(guest, title);
	await expect(guest.getByText('Gus Guest (You) is Maybe')).toBeVisible();
});

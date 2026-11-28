// "Fri, 6 November at 19:00". The date is whatever the organiser set, so it
// might not be a date we can read.
export function formatDate(date: string | null): string {
	if (!date) return 'Date not decided yet';
	const d = new Date(date);
	if (Number.isNaN(d.getTime())) return date;
	return d.toLocaleString(undefined, {
		weekday: 'short',
		day: 'numeric',
		month: 'long',
		hour: '2-digit',
		minute: '2-digit'
	});
}

/** "14:05" today, otherwise "6 Nov, 14:05". */
export function formatTime(ts: number): string {
	const d = new Date(ts);
	const time = d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' });
	if (d.toDateString() === new Date().toDateString()) return time;
	return `${d.toLocaleDateString(undefined, { day: 'numeric', month: 'short' })}, ${time}`;
}

const pad = (n: number, length = 2) => String(n).padStart(length, '0');

/** "2026-12-05", as a date field takes it, in your timezone. */
export const toDateField = (d: Date) =>
	`${pad(d.getFullYear(), 4)}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;

/** "19:00", as a time field takes it, in your timezone. */
export const toTimeField = (d: Date) => `${pad(d.getHours())}:${pad(d.getMinutes())}`;

/** The page address for an event. */
export const eventPath = (roomId: string) => `/event/${encodeURIComponent(roomId)}`;

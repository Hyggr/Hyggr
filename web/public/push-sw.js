// Push notifications, added to the generated service worker (vite.config.ts).
// Each push comes from Hyggr's push gateway (server/internal/push) as
// { title, body, room_id, event_id, unread }.

// The same as eventPath in src/lib/format.ts, which this file can't import.
const eventPath = (roomId) => `/event/${encodeURIComponent(roomId)}`;

// Safari, and every browser on an iPhone or iPad, ends the push subscription
// after a few pushes that show nothing.
const mustShow =
	/AppleWebKit/.test(self.navigator.userAgent) && !/Chrome\//.test(self.navigator.userAgent);

function readPush(event) {
	try {
		return event.data?.json() ?? {};
	} catch {
		// Not from the gateway, e.g. DevTools' default test push.
		return { body: event.data.text() };
	}
}

self.addEventListener('push', (event) => {
	const data = readPush(event);
	event.waitUntil(
		(async () => {
			// Someone looking at that event already sees the message.
			const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
			const watching =
				data.room_id &&
				windows.some(
					(w) =>
						w.focused &&
						w.visibilityState === 'visible' &&
						new URL(w.url).pathname === eventPath(data.room_id)
				);
			// One notification per event, replaced by newer ones.
			const tag = data.room_id || 'hyggr';
			const options = {
				body: data.body || '',
				tag,
				icon: '/pwa-192.png',
				badge: '/badge-96.png',
				data: { room_id: data.room_id || null }
			};
			if (watching) {
				if (!mustShow) return;
				// Shown silently and closed, only to keep the subscription.
				await self.registration.showNotification(data.title || 'Hyggr', {
					...options,
					silent: true
				});
				for (const n of await self.registration.getNotifications({ tag })) n.close();
				return;
			}
			await self.registration.showNotification(data.title || 'Hyggr', {
				...options,
				renotify: true
			});
			if (self.navigator.setAppBadge && data.unread) {
				await self.navigator.setAppBadge(data.unread).catch(() => {});
			}
		})()
	);
});

self.addEventListener('notificationclick', (event) => {
	event.notification.close();
	const roomId = event.notification.data && event.notification.data.room_id;
	const url = new URL(roomId ? eventPath(roomId) : '/', self.location.origin).href;
	event.waitUntil(
		(async () => {
			const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
			const win = windows[0];
			if (win) {
				await win.focus();
				// Fails for a window this worker doesn't control yet (open since before it started).
				if (await win.navigate(url).catch(() => null)) return;
			}
			await self.clients.openWindow(url);
		})()
	);
});

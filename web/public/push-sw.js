// Push notifications, added to the generated service worker (vite.config.ts).
// Each push comes from Hyggr's push gateway (server/internal/push) as
// { title, body, room_id, event_id, unread }.

const eventPath = (roomId) => `/event/${encodeURIComponent(roomId)}`;

self.addEventListener('push', (event) => {
	let data = {};
	try {
		data = event.data ? event.data.json() : {};
	} catch {
		data = { body: event.data ? event.data.text() : '' };
	}
	event.waitUntil(
		(async () => {
			// Someone looking at that event already sees the message. (Browsers
			// may still show a notification of their own if none is shown too
			// often; that's rare.)
			const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
			const watching =
				data.room_id &&
				windows.some(
					(w) =>
						w.focused &&
						w.visibilityState === 'visible' &&
						new URL(w.url).pathname === eventPath(data.room_id)
				);
			if (watching) return;
			await self.registration.showNotification(data.title || 'Hyggr', {
				body: data.body || '',
				// One notification per event, replaced by newer ones.
				tag: data.room_id || 'hyggr',
				renotify: true,
				icon: '/pwa-192.png',
				badge: '/pwa-192.png',
				data: { room_id: data.room_id || null }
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

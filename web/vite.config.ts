import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { VitePWA } from 'vite-plugin-pwa';

// In development, Vite serves the app on :5173 and forwards the server routes, so
// the browser only ever talks to one address (like Caddy does in production).
// `vite preview` forwards the same routes.
export default defineConfig(() => {
	// The environment variable HYGGR_API_PROXY points /api at another Go server,
	// as the end-to-end tests do (playwright.e2e.config.ts). Only the
	// environment counts, not .env files, so a forgotten one can't redirect it.
	const api = process.env.HYGGR_API_PROXY || 'http://127.0.0.1:3000';
	const synapse = 'http://127.0.0.1:8008';
	const serverRoutes = {
		// Our Go server.
		'/api': api,
		// The Matrix homeserver (Synapse).
		'/_matrix': synapse,
		// Synapse's own pages, e.g. where the link in a password reset email leads.
		'/_synapse/client': synapse,
		'/.well-known/matrix': synapse
	};
	// The light theme's canvas (frost-200 in app.css), for the splash screen and
	// title bar before the app has loaded.
	const canvas = '#dde6ef';
	return {
		plugins: [
			tailwindcss(),
			svelte(),
			// Makes the app installable (home screen, own window) and lets it start
			// without a network. The service worker exists only in builds, not in `vite`.
			// A new version waits until every window of the app is closed and takes over
			// on the next start, without asking: taking over at once would delete the
			// files of the version still running, which it may still load later.
			VitePWA({
				// The OS fetches these when installing; the page never loads them.
				includeManifestIcons: false,
				manifest: {
					name: 'Hyggr',
					short_name: 'Hyggr',
					description:
						'Plan events with friends: share a link, chat, vote on dates and places, and RSVP.',
					background_color: canvas,
					theme_color: canvas,
					icons: [
						{ src: 'pwa-192.png', sizes: '192x192', type: 'image/png' },
						{ src: 'pwa-512.png', sizes: '512x512', type: 'image/png' },
						{
							src: 'pwa-maskable-512.png',
							sizes: '512x512',
							type: 'image/png',
							purpose: 'maskable'
						}
					]
				},
				workbox: {
					// Shows push notifications (public/push-sw.js).
					importScripts: ['push-sw.js'],
					globPatterns: ['**/*.{js,css,html,svg,woff2}'],
					// Font subsets for scripts we don't expect; the browser only fetches them
					// for text that needs them.
					globIgnores: ['**/*-{cyrillic,cyrillic-ext,vietnamese}-*.woff2'],
					// Must reach the server, not get the app, e.g. the single sign-on redirect.
					navigateFallbackDenylist: Object.keys(serverRoutes).map(
						(path) => new RegExp(`^${path.replaceAll('.', '\\.')}/`)
					),
					// The encryption module is too big to precache (it would be downloaded
					// twice on the first visit), so it's kept once the app loads it with the
					// service worker running. Its name has a hash, so a kept copy never goes stale.
					runtimeCaching: [
						{
							urlPattern: /\/assets\/.*\.wasm$/,
							handler: 'CacheFirst',
							options: { cacheName: 'wasm', expiration: { maxEntries: 2 } }
						}
					]
				}
			})
		],
		server: {
			host: '127.0.0.1',
			port: 5173,
			strictPort: true,
			proxy: serverRoutes
		}
	};
});

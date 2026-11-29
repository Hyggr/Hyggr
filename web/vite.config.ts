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
	return {
		plugins: [
			tailwindcss(),
			svelte(),
			// Makes the app installable (home screen, own window) and lets it start
			// without a network. The service worker exists only in builds, not in `vite`.
			VitePWA({
				// A new version takes over on the next start, without asking.
				registerType: 'autoUpdate',
				// The glob below already precaches them.
				includeManifestIcons: false,
				manifest: {
					name: 'Hyggr',
					short_name: 'Hyggr',
					description:
						'Plan events with friends: share a link, chat, vote on dates and places, and RSVP.',
					start_url: '/',
					scope: '/',
					display: 'standalone',
					// The light theme's canvas.
					background_color: '#dde6ef',
					theme_color: '#dde6ef',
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
					globPatterns: ['**/*.{js,css,html,svg,png,jpg,woff2}'],
					// Paths the app doesn't route itself must reach the server, e.g. the
					// single sign-on redirect under /_matrix.
					navigateFallbackDenylist: [
						/^\/api\//,
						/^\/_matrix\//,
						/^\/_synapse\//,
						/^\/\.well-known\//
					],
					// The encryption module is too big to precache (it would be downloaded
					// twice on the first visit), so it's kept the first time the app loads it.
					// Its name has a hash, so a kept copy never goes stale.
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
			proxy: {
				// Our Go server.
				'/api': api,
				// The Matrix homeserver (Synapse).
				'/_matrix': 'http://127.0.0.1:8008',
				'/.well-known/matrix': 'http://127.0.0.1:8008'
			}
		}
	};
});

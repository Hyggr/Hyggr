import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// In development, Vite serves the app on :5173 and forwards the server routes, so
// the browser only ever talks to one address (like Caddy does in production).
// `vite preview` forwards the same routes.
export default defineConfig(() => {
	// The environment variable HYGGR_API_PROXY points /api at another Go server,
	// as the end-to-end tests do (playwright.e2e.config.ts). Only the
	// environment counts, not .env files, so a forgotten one can't redirect it.
	const api = process.env.HYGGR_API_PROXY || 'http://127.0.0.1:3000';
	return {
		plugins: [tailwindcss(), svelte()],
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

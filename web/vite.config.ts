import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// In development, Vite serves the app on :5173 and forwards the server routes, so
// the browser only ever talks to one address (like Caddy does in production).
export default defineConfig({
	plugins: [tailwindcss(), svelte()],
	server: {
		host: '127.0.0.1',
		port: 5173,
		strictPort: true,
		proxy: {
			// Our Go server.
			'/api': 'http://127.0.0.1:3000',
			// The Matrix homeserver (Synapse).
			'/_matrix': 'http://127.0.0.1:8008',
			'/.well-known/matrix': 'http://127.0.0.1:8008'
		}
	}
});

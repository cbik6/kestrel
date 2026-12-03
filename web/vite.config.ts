import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		sveltekit({
			// A static single-page app, embedded into the Go binary.
			adapter: adapter({ pages: 'build', assets: 'build', fallback: 'index.html' })
		})
	],
	server: {
		// `npm run dev` talks to a Kestrel server running on port 8080.
		proxy: { '/api': 'http://localhost:8080' }
	}
});

import tailwindcss from '@tailwindcss/vite';
import { sveltekit } from '@sveltejs/kit/vite';
import adapter from '@sveltejs/adapter-node';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vite';

export default defineConfig({
	// SvelteKit 3 takes its options here instead of svelte.config.js
	plugins: [
		tailwindcss(),
		sveltekit({
			adapter: adapter(),
			preprocess: vitePreprocess(),
			// Enables `*.remote.ts` files (`query`, `form`, `command`). Still experimental in kit 3.
			experimental: { remoteFunctions: true }
		})
	]
});

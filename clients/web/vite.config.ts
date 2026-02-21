import { paraglideVitePlugin } from '@inlang/paraglide-js';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vitest/config';
import { sveltekit } from '@sveltejs/kit/vite';
import { nodePolyfills } from 'vite-plugin-node-polyfills';

// More info at: https://storybook.js.org/docs/next/writing-tests/integrations/
export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit(),
		paraglideVitePlugin({
			project: './project.inlang',
			outdir: './src/lib/paraglide'
		}),
		nodePolyfills({
			include: ['events', 'util', 'stream'],
			globals: { Buffer: true, global: true, process: true }
		})
	],
	ssr: {
		noExternal: ['@livekit/components-svelte']
	},
	test: {
		expect: {
			requireAssertions: true
		},
		include: ['src/**/*.{test,spec}.{js,ts}'],
		exclude: ['src/**/*.svelte.{test,spec}.{js,ts}']
	}
});

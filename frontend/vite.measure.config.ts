import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
export default defineConfig({
  plugins: [svelte()],
  build: { outDir: '.measure', emptyOutDir: true, rollupOptions: {
    input: { svelte: 'src/measure/svelte.ts', vue: 'src/measure/vue.ts' },
    output: { entryFileNames: '[name].js' }
  } }
});

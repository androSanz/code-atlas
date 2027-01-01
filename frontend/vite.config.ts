import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import vue from '@vitejs/plugin-vue';
export default defineConfig({
  base: '/modern/',
  plugins: [svelte(), vue()],
  build: {
    outDir: '../internal/webassets/files/modern', emptyOutDir: true,
    rollupOptions: { input: { index: 'index.html', prototype: 'prototype.html' } }
  }
});

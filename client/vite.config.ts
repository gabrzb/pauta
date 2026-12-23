import { fileURLToPath } from 'node:url';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite-plus';

export default defineConfig({
    plugins: [react(), tailwindcss()],
    // The site's components and theme, so both look the same.
    resolve: { alias: { '@': fileURLToPath(new URL('../resources/js', import.meta.url)) } },
    server: { port: 5174, strictPort: true, watch: { ignored: ['**/.mygo/**', '**/build/**'] } },
});

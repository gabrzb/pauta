import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**', 'client/dist/**', 'client/build/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**', 'client/src/mygo.ts'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: [
                'resources/css/app.css',
                'resources/js/app.tsx',
                ...['pt', 'en', 'es'].map((language) => `resources/js/lang/${language}/load.ts`),
            ],
            refresh: false,
            detectTls: false,
        }),
        inertia({ ssr: false }),
        react(),
        tailwindcss(),
    ]),
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
});

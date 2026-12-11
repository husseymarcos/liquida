import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
        jsPlugins: ['./lint/design-system.js'],
        overrides: [
            {
                files: ['resources/js/**/*.{ts,tsx}'],
                rules: { 'design-system/no-raw-styles': 'error' },
            },
            {
                // The design system itself and its catalogue define the raw values.
                files: ['resources/js/components/system.tsx', 'resources/js/pages/DesignSystem.tsx'],
                rules: { 'design-system/no-raw-styles': 'off' },
            },
        ],
    },
    // Pre-commit (.vite-hooks/pre-commit runs `vp staged`; `npm install` enables it).
    staged: {
        '*.{ts,tsx,js,css,json}': 'vp check --fix',
        '*.go': 'gofmt -w',
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
        tailwindcss(),
    ]),
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
});

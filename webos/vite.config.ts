import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig(({ command, mode }) => {
  if (command === 'build' && !loadEnv(mode, process.cwd(), 'VITE_').VITE_API_BASE_URL) {
    throw new Error('Configura VITE_API_BASE_URL en .env.local antes de empaquetar LG');
  }
  return {
    plugins: [react(), {
      name: 'webos-classic-script',
      transformIndexHtml: {
        order: 'post',
        handler(html) { return html.replace(/<script type="module" crossorigin src=/g, '<script defer src='); },
      },
    }],
    base: './',
    build: {
      target: 'chrome79', cssTarget: 'chrome79', sourcemap: false,
      rollupOptions: { output: { format: 'iife', inlineDynamicImports: true } },
    },
    test: { environment: 'node', include: ['src/**/*.test.ts', 'src/**/*.test.tsx'] },
  };
});

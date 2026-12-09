import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';
import { rejectTVClientSecrets, validateTVApiURL } from '../scripts/validate-tv-api-url.mjs';

export default defineConfig(({ command, mode }) => {
  const env = loadEnv(mode, process.cwd(), 'VITE_');
  rejectTVClientSecrets(env);
  if (command === 'build' && mode === 'production') {
    validateTVApiURL(env.VITE_API_BASE_URL);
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

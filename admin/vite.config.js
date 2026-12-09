import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
export default defineConfig({
    base: process.env.NODE_ENV === 'production' ? '/admin/' : '/',
    plugins: [react()],
    server: {
        port: 5174,
        proxy: {
            '/v1': {
                target: 'http://localhost:8080',
                changeOrigin: true,
                secure: false,
            },
            '/assets': {
                target: 'http://localhost:8080',
                changeOrigin: true,
                secure: false,
            },
        },
    },
});

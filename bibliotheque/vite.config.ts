import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react()],
  base: '/github.io/bibliotheque/',
  server: {
    proxy: {
      '/api': process.env.VITE_API_PROXY ?? 'http://localhost:8080',
      '/health': process.env.VITE_API_PROXY ?? 'http://localhost:8080',
    },
  },
  build: {
    outDir: process.env.OUT_DIR ?? 'dist',
  },
  optimizeDeps: {
    exclude: ['lucide-react'],
  },
});

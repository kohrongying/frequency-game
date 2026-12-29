import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  // The game test sets this so that it can run beside `make web-dev`.
  cacheDir: process.env.VITE_CACHE_DIR,
});

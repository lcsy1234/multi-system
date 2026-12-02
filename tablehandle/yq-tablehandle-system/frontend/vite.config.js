import { defineConfig } from 'vite';

export default defineConfig({
  css: { postcss: { plugins: [] } },
  worker: { format: 'iife', rollupOptions: { output: { inlineDynamicImports: true } } },
  server: {
    host: '127.0.0.1', port: 5175, strictPort: true,
    proxy: { '/api': process.env.TABLEHANDLE_API || 'http://127.0.0.1:8191' },
  },
});

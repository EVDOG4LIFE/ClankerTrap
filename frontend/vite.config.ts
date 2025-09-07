import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vitejs.dev/config/
const backendOrigin = process.env.VITE_BACKEND_ORIGIN || 'http://localhost:8080'

export default defineConfig({
  plugins: [react()],
  server: {
    host: true,
    port: 3000,
    proxy: {
      // Proxy API requests to the Go backend during development
      '/api': {
        target: backendOrigin,
        changeOrigin: true,
        secure: false,
      },
      '/healthz': {
        target: backendOrigin,
        changeOrigin: true,
        secure: false,
      },
      '/readyz': {
        target: backendOrigin,
        changeOrigin: true,
        secure: false,
      },
    },
  },
  build: {
    outDir: 'dist',
    assetsDir: 'assets',
    sourcemap: false,
    rollupOptions: {
      output: {
        manualChunks: {
          vendor: ['react', 'react-dom'],
          ui: ['@radix-ui/react-tabs', '@radix-ui/react-toast', '@radix-ui/react-dialog'],
          utils: ['axios', 'react-dropzone', 'lucide-react'],
        },
      },
    },
  },
  define: {
    // Define environment variables
    'process.env': {},
  },
});
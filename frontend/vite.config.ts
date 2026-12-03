import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  server: {
    proxy: {
      "/accounts": "http://localhost:5000",
      "/calculate": "http://localhost:5000",
    }  
  },
  plugins: [react()],
})

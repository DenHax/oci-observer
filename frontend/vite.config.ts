import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      "/api": {
        target: "http://dhlaptop.duckdns.org:8080",
        changeOrigin: true,
      },
    },
  },
});

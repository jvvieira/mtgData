import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import ui from "@nuxt/ui/vite";

export default defineConfig({
  plugins: [
    vue(),
    ui({
      ui: {
        colors: {
          primary: "green",
          neutral: "slate",
        },
      },
    }),
  ],
  server: {
    proxy: {
      "/api": "http://localhost:8081",
    },
  },
  test: {
    environment: "happy-dom",
  },
});

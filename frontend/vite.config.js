import { defineConfig } from "vite";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: [tailwindcss()],
  server: {
    proxy: {
      "/entities": "http://127.0.0.1:34116",
      "/fields": "http://127.0.0.1:34116",
      "/mapping-fields": "http://127.0.0.1:34116",
      "/websites": "http://127.0.0.1:34116",
      "/website-forms": "http://127.0.0.1:34116",
    },
  },
});

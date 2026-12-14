import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "astro/config";

export default defineConfig({
  site: "https://snipple.caygnus.com",
  base: "/",
  output: "static",
  trailingSlash: "never",
  vite: {
    plugins: [tailwindcss()],
    build: {
      assetsInlineLimit: (file) =>
        file.includes("/assets/thumbs/") ? false : undefined,
    },
  },
  build: { format: "file" },
});

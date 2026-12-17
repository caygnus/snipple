import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "astro/config";
import { siteUrl } from "./src/data/site.ts";

export default defineConfig({
  site: siteUrl,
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

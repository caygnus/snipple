import { defineConfig } from "astro/config";

export default defineConfig({
  site: "https://snipple.caygnus.com",
  base: "/",
  output: "static",
  trailingSlash: "never",
  build: { format: "file" },
});

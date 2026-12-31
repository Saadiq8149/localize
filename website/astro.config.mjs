import { defineConfig } from "astro/config";

export default defineConfig({
  site: "https://saadiq8149.github.io",
  base: process.env.SITE_BASE || "/",
  output: "static",
  build: { format: "file" },
});

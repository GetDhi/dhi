import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import path from "path";

export default defineConfig({
  base: "/admin/",
  resolve: {
    alias: {
      $lib: path.resolve("./src/lib"),
    },
    conditions: ["browser"],
  },
  plugins: [svelte()],
  build: {
    outDir: "dist",
    emptyOutDir: true,
    chunkSizeWarningLimit: 600,
    rollupOptions: {
      output: {
        manualChunks(id) {
          const normalized = id.replace(/\\/g, "/");

          if (!normalized.includes("/node_modules/")) {
            return undefined;
          }

          if (
            normalized.includes("/lowlight/") ||
            normalized.includes("/highlight.js/")
          ) {
            return "code-vendor";
          }

          if (
            normalized.includes("/@tiptap/") ||
            normalized.includes("/prosemirror")
          ) {
            return "editor-vendor";
          }

          if (
            normalized.includes("/bits-ui/") ||
            normalized.includes("/@floating-ui/") ||
            normalized.includes("/clsx/") ||
            normalized.includes("/tailwind-merge/") ||
            normalized.includes("/tailwind-variants/") ||
            normalized.includes("/@internationalized/date/")
          ) {
            return "ui-vendor";
          }

          if (normalized.includes("/@lucide/svelte/")) {
            return "vendor-lucide";
          }

          return undefined;
        },
      },
    },
  },
  server: {
    port: 5173,
    proxy: {
      "/api": "http://localhost:8080",
      "/health": "http://localhost:8080",
      "/uploads": "http://localhost:8080",
    },
  },
});

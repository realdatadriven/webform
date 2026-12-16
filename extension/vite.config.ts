import { resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vitest/config";

const projectRoot = fileURLToPath(new URL(".", import.meta.url));
export default defineConfig(({ mode }) => {
  const entry = mode === "background" || mode === "content" ? mode : "panel";
  const input = entry === "panel"
    ? resolve(projectRoot, "src/side-panel.html")
    : resolve(projectRoot, `src/${entry}.ts`);
  return {
    root: resolve(projectRoot, "src"),
    publicDir: resolve(projectRoot, "public"),
    test: {
      environment: "node",
      include: ["../tests/**/*.test.ts"],
    },
    build: {
      outDir: resolve(projectRoot, "dist"),
      emptyOutDir: entry === "panel",
      rollupOptions: {
        input,
        output: {
          format: entry === "panel" ? "es" : "iife",
          entryFileNames: entry === "panel" ? "[name].js" : `${entry}.js`,
          chunkFileNames: "chunks/[name].js",
        },
      },
    },
  };
});

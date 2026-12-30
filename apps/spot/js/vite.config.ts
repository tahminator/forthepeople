import path from "node:path";

import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

const root = import.meta.dirname;

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      "@": path.resolve(root, "src"),
      "@forthepeople/ui": path.resolve(root, "../../../packages/ui/src"),
    },
    dedupe: ["react", "react-dom", "react-router", "sonner"],
  },
  server: { port: 5176, strictPort: true },
});

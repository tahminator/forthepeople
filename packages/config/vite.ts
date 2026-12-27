import path from "node:path";

import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";
import type { PluginOption, UserConfig } from "vite";
import { VitePWA } from "vite-plugin-pwa";

const packagesDir = path.resolve(import.meta.dirname, "..");

const themeColor = "#f2f2f7";

interface AppViteOptions {
  root: string;
  name: string;
  description: string;
  apiPort: number;
  devPort?: number;
  serverPaths: RegExp[];
  plugins?: PluginOption[];
  entries?: string[];
  pwa?: boolean;
}

function devServer(options: AppViteOptions): NonNullable<UserConfig["server"]> {
  const apiTarget = `http://localhost:${String(options.apiPort)}`;

  return {
    ...(options.devPort === undefined ? {} : { port: options.devPort, strictPort: true }),
    proxy: Object.fromEntries(
      options.serverPaths.map((serverPath) => [serverPath.source, apiTarget]),
    ),
  };
}

function buildInputs(options: AppViteOptions): NonNullable<UserConfig["build"]> {
  const entries = ["index", ...(options.entries ?? [])];

  return {
    rolldownOptions: {
      input: Object.fromEntries(
        entries.map((entry) => [
          entry === "index" ? "app" : entry,
          path.resolve(options.root, `${entry}.html`),
        ]),
      ),
    },
  };
}

function pwa(options: AppViteOptions): PluginOption {
  return VitePWA({
    strategies: "injectManifest",
    srcDir: "src",
    filename: "sw.ts",
    registerType: "prompt",
    injectRegister: false,
    includeAssets: [
      "favicon.ico",
      "apple-touch-icon-180x180.png",
      "apple-touch-icon-180x180-dark.png",
      "logo.svg",
    ],
    manifest: {
      name: options.name,
      short_name: options.name,
      description: options.description,
      display: "standalone",
      start_url: "/",
      scope: "/",
      theme_color: themeColor,
      background_color: themeColor,
      icons: [
        { src: "pwa-64x64.png", sizes: "64x64", type: "image/png" },
        { src: "pwa-192x192.png", sizes: "192x192", type: "image/png" },
        { src: "pwa-512x512.png", sizes: "512x512", type: "image/png" },
        {
          src: "maskable-icon-512x512.png",
          sizes: "512x512",
          type: "image/png",
          purpose: "maskable",
        },
      ],
    },
  });
}

export function defineAppConfig(options: AppViteOptions): UserConfig {
  return defineConfig({
    plugins: [
      ...(options.plugins ?? []),
      react(),
      tailwindcss(),
      ...(options.pwa === false ? [] : [pwa(options)]),
    ],
    ...(options.entries === undefined ? {} : { build: buildInputs(options) }),
    resolve: {
      alias: {
        "@": path.resolve(options.root, "src"),
        "@forthepeople/ui": path.resolve(packagesDir, "ui/src"),
        "@forthepeople/platform": path.resolve(packagesDir, "platform/src"),
      },
      dedupe: ["react", "react-dom", "react-router", "@tanstack/react-query", "sonner"],
    },
    server: devServer(options),
  });
}

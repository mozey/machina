import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import wails from "@wailsio/runtime/plugins/vite";
import { agentSourcePlugin } from "./vite/agent-source-plugin.ts";

export default defineConfig({
  plugins: [svelte(), tailwindcss(), wails("./bindings"), agentSourcePlugin()],
  server: {
    host: "127.0.0.1",
    port: 9245,
    strictPort: true,
  },
});

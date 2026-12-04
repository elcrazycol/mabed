import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
  },
  // The SDK is a workspace source package; let Vite transpile it instead of
  // pre-bundling it.
  optimizeDeps: {
    exclude: ["@mabed/sdk"],
  },
});

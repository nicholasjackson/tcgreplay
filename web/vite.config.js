import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import path from 'node:path';

const addr = process.env.TCGREPLAY_ADDR || '127.0.0.1:7777';
// TCGREPLAY_LAN=1 serves the dev board to other devices on the network (a
// phone, a tablet). The daemon answers only loopback Host and Origin
// headers, so the proxy rewrites both; Vite's own host check still turns
// away DNS rebinding. Anyone on the network can then use the board.
const lan = !!process.env.TCGREPLAY_LAN;
const asLocal = lan ? { changeOrigin: true, headers: { origin: `http://${addr}` } } : {};

// The build lands inside the Go package so go:embed can reach it
// (go:embed cannot read parent directories).
export default defineConfig({
  // Tailwind CSS v4 styles the shadcn-svelte components in src/lib/components/ui
  // (components.json); $lib is the alias their imports use.
  plugins: [tailwindcss(), svelte()],
  resolve: { alias: { $lib: path.resolve('./src/lib') } },
  build: {
    outDir: '../internal/webui/dist/app',
    emptyOutDir: true,
  },
  server: {
    host: lan || undefined,
    // The About panel imports the notice the website also shows
    // (internal/notice/notice.json), and main.js the shared design tokens
    // (internal/design/tokens.css), both outside this folder; the dev
    // server may serve those folders too. The build reads them either way.
    fs: { allow: ['.', '../internal/notice', '../internal/design'] },
    // `npm run dev` proxies to a running tcgreplay binary, at
    // TCGREPLAY_ADDR if set (make dev-ui points it at the dev daemon).
    proxy: {
      '/ws': { target: `ws://${addr}`, ws: true, ...asLocal },
      '/api': { target: `http://${addr}`, ...asLocal },
    },
  },
});

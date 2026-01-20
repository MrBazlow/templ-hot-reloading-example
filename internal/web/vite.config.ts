import { resolve, relative, extname } from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig, type Plugin } from "vite";
import { globSync } from "glob";

async function isServerReady(): Promise<boolean> {
  return await fetch("/health")
    .then((response) => {
      return response.ok;
    })
    .catch(() => {
      return false;
    });
}

async function waitForServerReady(
  retries = 10,
  interval = 150,
): Promise<boolean> {
  await new Promise<void>((resolve) => setTimeout(resolve, interval));

  for (let i = 0; i < retries; i++) {
    if (await isServerReady()) {
      return true;
    }

    await new Promise<void>((resolve) => setTimeout(resolve, interval));
  }

  return false;
}

function templHotModuleReloadPlugin(): Plugin {
  return {
    name: "templ-hmr-plugin",
    async handleHotUpdate({ server, modules }) {
      console.log(modules);
      if (modules.length === 0) {
        return [];
      }

      await waitForServerReady();
      server.ws.send({ type: "full-reload" });
      return [];
    },
  };
}

export default defineConfig({
  plugins: [],
  build: {
    outDir: "dist",
    emptyOutDir: true,
    manifest: true,
    rollupOptions: {
      input: Object.fromEntries(
        globSync("src/**/*.{ts,js}").map((file) => [
          relative("src", file.slice(0, file.length - extname(file).length)),
          fileURLToPath(new URL(file, import.meta.url)),
        ]),
      ),
    },
  },
  server: {
    hmr: true,
    strictPort: true,
  },
  clearScreen: false,
});

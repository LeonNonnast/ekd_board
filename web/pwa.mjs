import { readFile } from "node:fs/promises";
// Build-time public allowlist. No runtime package or arbitrary cache writes.
/** @returns {import('vite').Plugin} */
export function publicOffline() {
  return {
    name: "public-offline",
    async generateBundle(_, bundle) {
      const files = Object.keys(bundle)
        .filter((name) => {
          if (!name.startsWith("assets/")) return false;
          const item = bundle[name];
          // The history chart is route-only, including service-worker traffic.
          return (
            item.type !== "chunk" ||
            !Object.keys(item.modules).some(
              (id) =>
                /node_modules\/(echarts|zrender)\//.test(id) ||
                id.endsWith("/src/history/HistoryChart.vue") ||
                id.endsWith("/src/views/History.vue"),
            )
          );
        })
        .map((name) => "/" + name);
      const pages = ["/", "/hilfe", "/beispiel"];
      const urls = [
        ...pages,
        ...files,
        "/assets/mark.svg",
        "/assets/login-qr.svg",
        "/manifest.webmanifest",
      ];
      const publicContent = await Promise.all(
        [
          "/assets/mark.svg",
          "/assets/login-qr.svg",
          "/manifest.webmanifest",
        ].map((path) =>
          readFile(new URL("./public" + path, import.meta.url), "utf8"),
        ),
      );
      const version = Array.from(
        new Uint8Array(
          await crypto.subtle.digest(
            "SHA-256",
            new TextEncoder().encode(
              JSON.stringify([bundle, ...publicContent]),
            ),
          ),
        ),
      )
        .map((b) => b.toString(16).padStart(2, "0"))
        .join("")
        .slice(0, 16);
      this.emitFile({
        type: "asset",
        fileName: "sw.js",
        source: `
const CACHE = 'energy-public-${version}';
const URLS = ${JSON.stringify(urls)};
const PAGES = ${JSON.stringify(pages)};
self.addEventListener('install', event => event.waitUntil((async () => {
 const cache = await caches.open(CACHE);
 for (const url of URLS) {
  const response = await fetch(url, { credentials: 'omit', cache: 'reload', redirect: 'error' });
  if (!response.ok || response.type !== 'basic') throw new Error('Public cache install failed');
  await cache.put(url, response);
 }
 await self.skipWaiting();
})()));
self.addEventListener('activate', event => event.waitUntil((async () => {
 for (const name of await caches.keys()) if (name.startsWith('energy-public-') && name !== CACHE) await caches.delete(name);
 await self.clients.claim();
})()));
self.addEventListener('fetch', event => {
 const request = event.request;
 const url = new URL(request.url);
 // Exact allowlist: API, SSE, exports, private routes, query strings and POST
 // are never intercepted, cached, or served an offline navigation fallback.
 if (request.method !== 'GET' || url.origin !== self.location.origin || url.search || !URLS.includes(url.pathname)) return;
 if (request.mode === 'navigate' && !PAGES.includes(url.pathname)) return;
 event.respondWith((async () => {
  const cached = await (await caches.open(CACHE)).match(url.pathname);
  return cached || fetch(new Request(request, {credentials: 'omit'}));
 })());
});
`,
      });
    },
  };
}

// Online only. Never cache workout data, and leave saves and assets to the browser.
// The page is inline so it always matches this version of the worker.
const offline = `<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<meta name="theme-color" content="#101113">
<title>Workout Buddy</title>
<style>
:root { color-scheme: dark }
body { background: #101113; color: #f7f8fa; font: 16px/1.45 system-ui; max-width: 580px; margin: 0 auto; padding: calc(25vh + env(safe-area-inset-top)) 24px 24px; text-align: center }
button { background: #c0fa62; color: #182207; border: 0; border-radius: 10px; min-height: 52px; width: 100%; font: 600 16px system-ui }
</style>
<h1>Can’t reach Workout Buddy</h1>
<p>Check your connection to the home network. Sets already saved are safe on the server.</p>
<button onclick="location.reload()">Retry</button>
</html>`;

const unreachable = () => new Response(offline, {
  status: 503,
  headers: {"Content-Type": "text/html; charset=utf-8", "Cache-Control": "no-store"},
});

self.addEventListener("install", () => self.skipWaiting());
self.addEventListener("activate", event => event.waitUntil(self.clients.claim()));
self.addEventListener("fetch", event => {
  const {mode, method} = event.request;
  if (mode !== "navigate" || method !== "GET") return;
  event.respondWith(fetch(event.request).then(response => {
    // The proxy answers in plain text while the app is down. The app's own errors are HTML.
    const proxyError = [502, 503, 504].includes(response.status)
      && !(response.headers.get("Content-Type") || "").startsWith("text/html");
    return proxyError ? unreachable() : response;
  }, unreachable));
});

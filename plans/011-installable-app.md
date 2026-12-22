# 011 · Installable app (PWA)

**Status** Draft

**Dependencies** 002, 004, 010 (served over trusted HTTPS)

## Objective

Install Workout Buddy on a phone home screen and open it full screen, without browser controls.

## Requirements and design decisions

- **Installable, online only.** Logging still requires the home server. This keeps the roadmap's "no offline mode" constraint and avoids queued sets conflicting with one-use card tokens.
- **Manifest.** Standalone display, start URL and scope of `/`, the existing dark background and a barbell icon based on the header mark. Provide 192 and 512 px icons, a maskable icon and a 180 px Apple touch icon.
- **Minimal service worker.** Serve it from `/sw.js` so it covers the whole app. It handles page loads only: always go to the network, and show a small embedded "Can't reach Workout Buddy" page with a Retry button if the request fails. It never caches workout pages or static assets and never intercepts saves, so deployments show up immediately and stale sets are never displayed.
- **Reload control.** An installed app has no browser reload button, but existing save errors tell the lifter to reload. Add a Reload button to the shared header. Give full-page server errors a Retry link as well.
- **Screen edges.** Extend the background behind the status bar and home indicator while keeping the header and bottom navigation inside the safe areas.
- **No new dependencies.** Embed plain files in the Go binary. Commit the generated PNG icons alongside their SVG source.

## Data model

No database changes. The browser stores only the offline page.

## Implementation checklist

- [ ] Add the icons, manifest and page metadata
- [ ] Serve the manifest and service worker with correct content types and `Cache-Control: no-cache`
- [ ] Add the service worker and offline page
- [ ] Add the Reload button and Retry links on full-page errors
- [ ] Adjust safe-area spacing
- [ ] Document installation and the HTTPS requirement in the README

## Acceptance criteria and edge cases

- The app installs from Safari on iPhone and Chrome on Android, with the right name and icon, and opens without browser controls.
- Opening the app with the server unreachable shows the offline page. Retry returns to the app once the server is back.
- A save attempted while disconnected still reports "Save unconfirmed" and is never replayed later.
- A database outage still shows the server's own error, with a way to retry.
- A new deployment appears on the next load without reinstalling.
- The app works normally in a browser tab, over plain HTTP and without service worker support.

## Testing strategy

Go tests cover routes, content types, cache headers, manifest icon paths and error-page retry links. Browser checks cover worker registration, an outage during page load and during a save, and recovery. Final installation and safe-area checks need Eric's phone, against the HTTPS install.

## Out of scope

Offline logging or viewing, push notifications, background sync, rest timers, app store packaging and automatic refresh on resume.

## Open questions

1. Is online only right, or does the gym lose Wi-Fi often enough to justify offline logging? Offline logging would need its own plan covering a local queue, retry-safe saves and conflict handling.
2. Installation can only be tested over HTTPS, and pushing to main deploys. Is it acceptable to accept the feature from local browser checks, then verify on the phone after deployment? The alternative is a temporary HTTPS address for the local build before acceptance.

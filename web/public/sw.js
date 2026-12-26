self.addEventListener("install", () => self.skipWaiting());
self.addEventListener("activate", (event) =>
  event.waitUntil(self.clients.claim()),
);

self.addEventListener("push", (event) => {
  const { title, body, path, tag } = event.data.json();
  event.waitUntil(
    self.registration.showNotification(title, {
      body,
      tag,
      // Without it, a second question of the same session replaces the first in silence.
      renotify: true,
      icon: "/icon-192.png",
      data: { path },
    }),
  );
});

self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  const url = new URL(event.notification.data.path, self.location.origin).href;
  event.waitUntil(open(url));
});

async function open(url) {
  const pages = await self.clients.matchAll({ type: "window" });
  const addresses = await Promise.all(pages.map(addressOf));
  const there = pages[addresses.indexOf(url)];
  if (there) return there.focus();
  // The phone freezes pages left in the background: the address first loaded is then all there is.
  const frozen = pages.find((page, i) => !addresses[i] && page.url === url);
  if (frozen) {
    await frozen.focus();
    // That spent the tap, so no window can be opened any more: a page that had moved is led back,
    // even from a terminal, which goes on running.
    return (await addressOf(frozen)) === url || frozen.navigate(url);
  }
  // A page that shows a terminal is in use, and one that does not answer may be: both stay as they are.
  const free =
    pages[
      addresses.findIndex(
        (address) => address && !address.includes("/terminals/"),
      )
    ];
  if (!free) return self.clients.openWindow(url);
  await free.focus();
  return free.navigate(url);
}

// page.url stays the address first loaded, whatever the app has shown since.
function addressOf(page) {
  return new Promise((resolve) => {
    const { port1, port2 } = new MessageChannel();
    port1.onmessage = (event) => resolve(event.data);
    setTimeout(resolve, 500);
    page.postMessage("address", [port2]);
  });
}

self.addEventListener("pushsubscriptionchange", (event) =>
  event.waitUntil(renew(event.newSubscription)),
);

async function renew(made) {
  const subscription = made ?? (await subscribeAgain());
  await fetch("/api/push/subscription", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(subscription),
  });
}

async function subscribeAgain() {
  const { publicKey } = await (await fetch("/api/push")).json();
  return self.registration.pushManager.subscribe({
    userVisibleOnly: true,
    applicationServerKey: publicKey,
  });
}

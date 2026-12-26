const script = "/sw.js";
const wantedKey = "regie.notifications";

export function pushSupported(): boolean {
  return (
    "serviceWorker" in navigator &&
    "PushManager" in window &&
    "Notification" in window
  );
}

// Chrome may turn a request down without showing it: the permission stays at "default", as it does
// when the user only closes the request.
export const pushBlocked = () => Notification.permission !== "granted";

async function currentSubscription(): Promise<PushSubscription | null> {
  const registration = await navigator.serviceWorker.getRegistration();
  return (await registration?.pushManager.getSubscription()) ?? null;
}

function keyBytes(key: string) {
  const text = atob(key.replaceAll("-", "+").replaceAll("_", "/"));
  return Uint8Array.from(text, (letter) => letter.charCodeAt(0));
}

const sameKey = (subscription: PushSubscription, key: Uint8Array) => {
  const used = subscription.options.applicationServerKey;
  return !!used && new Uint8Array(used).join() === key.join();
};

async function subscribeFor(publicKey: string): Promise<PushSubscription> {
  // Kept apart from the subscription, which the browser may drop or fail to replace.
  localStorage.setItem(wantedKey, "on");
  await navigator.serviceWorker.register(script);
  const { pushManager } = await navigator.serviceWorker.ready;
  const key = keyBytes(publicKey);
  const existing = await pushManager.getSubscription();
  if (existing && sameKey(existing, key)) return existing;
  // A subscription made for another hub's key cannot be used, nor replaced while it stands.
  await existing?.unsubscribe();
  return pushManager.subscribe({
    userVisibleOnly: true,
    applicationServerKey: key,
  });
}

// The device's subscription, made anew if it is lost or was for the keys of another hub; null when
// the user wants none.
export async function keptSubscription(
  publicKey: string,
): Promise<PushSubscription | null> {
  if (Notification.permission !== "granted") return null;
  const wanted =
    localStorage.getItem(wantedKey) !== null || (await currentSubscription());
  return wanted ? subscribeFor(publicKey) : null;
}

export async function unsubscribe() {
  const subscription = await currentSubscription();
  if (subscription && !(await subscription.unsubscribe()))
    throw new Error("still subscribed");
  localStorage.removeItem(wantedKey);
}

export async function subscribe(publicKey: string): Promise<PushSubscription> {
  // Browsers ask only while they answer a tap, so nothing slow may come before this.
  if ((await Notification.requestPermission()) !== "granted")
    throw new Error("notifications refused");
  try {
    return await subscribeFor(publicKey);
  } catch (error) {
    localStorage.removeItem(wantedKey);
    throw error;
  }
}

export function tellWorkerTheAddress() {
  if (!("serviceWorker" in navigator)) return;
  navigator.serviceWorker.addEventListener("message", (event) => {
    if (event.data === "address") event.ports[0].postMessage(location.href);
  });
}

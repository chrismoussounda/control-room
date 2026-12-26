import { useSyncExternalStore } from "react";
import { phoneLayoutQuery } from "@/lib/layout";

function subscribe(changed: () => void) {
  const query = phoneLayoutQuery();
  query?.addEventListener("change", changed);
  return () => query?.removeEventListener("change", changed);
}

export function usePhoneLayout(): boolean {
  return useSyncExternalStore(
    subscribe,
    () => phoneLayoutQuery()?.matches ?? false,
  );
}

import { useCallback, useSyncExternalStore } from "react";
import { deskLayoutQuery, phoneLayoutQuery } from "@/lib/layout";

function useLayout(queryOf: () => MediaQueryList | undefined): boolean {
  const subscribe = useCallback(
    (changed: () => void) => {
      const query = queryOf();
      query?.addEventListener("change", changed);
      return () => query?.removeEventListener("change", changed);
    },
    [queryOf],
  );
  return useSyncExternalStore(subscribe, () => queryOf()?.matches ?? false);
}

export const usePhoneLayout = () => useLayout(phoneLayoutQuery);
export const useDeskLayout = () => useLayout(deskLayoutQuery);

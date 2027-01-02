import { useLocation, useRouter } from "@tanstack/react-router";
import { useCallback, useEffect } from "react";
import { openTab, shownTab, titleOf } from "@/lib/desk-model";
import { isDeskPath, linkTo, tabOfPath } from "@/lib/desk-tabs";
import { changeDesk, useDeskStore } from "@/stores/desk";

// The address opens its tab, and the tab in use writes its address.
export function useDeskRoute() {
  const router = useRouter();
  const pathname = useLocation({ select: ({ pathname }) => pathname });
  const title = useLocation({ select: ({ state }) => state.title });
  const visit = useLocation({ select: ({ state }) => state.__TSR_key });
  const shown = useDeskStore(shownTab);

  const writeAddress = useCallback(() => {
    const desk = useDeskStore.getState();
    const tab = shownTab(desk);
    const link = linkTo(tab);
    const path = router.latestLocation.pathname;
    // On its way to another page, the desk is still there for a moment.
    if (!isDeskPath(path) || path === router.buildLocation(link).pathname)
      return;
    void router.navigate({
      ...link,
      state: { title: titleOf(desk, tab) },
      replace: true,
    });
  }, [router]);

  useEffect(() => {
    const id = tabOfPath(pathname);
    if (id) changeDesk((desk) => openTab(desk, { id, title, data: null }));
    else writeAddress();
  }, [pathname, title, visit, writeAddress]);

  useEffect(writeAddress, [shown, writeAddress]);
}

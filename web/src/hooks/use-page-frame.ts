import { useLocation } from "@tanstack/react-router";
import { isDeskPath } from "@/lib/desk-tabs";
import { useDeskLayout, usePhoneLayout } from "./use-phone-layout";

// What stands around the page. A phone has no height to spare: the picker shows only where it
// filters something, and a terminal, a conversation or a browser gets the whole screen under the top bar.
export function usePageFrame() {
  const phone = usePhoneLayout();
  const wide = useDeskLayout();
  const path = useLocation({ select: (location) => location.pathname });

  return {
    phone,
    onDesk: wide && isDeskPath(path),
    picker: !phone || path === "/" || path === "/projects",
    footer: phone && !/\/(terminals|sessions|subagents|browser)\//.test(path),
  };
}

import { useLocation } from "@tanstack/react-router";
import { usePhoneLayout } from "./use-phone-layout";

// What stands around the page. A phone has no height to spare: the picker shows only where it
// filters something, and a terminal, a conversation or a browser gets the whole screen under the top bar.
export function usePageFrame() {
  const phone = usePhoneLayout();
  const path = useLocation({ select: (location) => location.pathname });

  return {
    phone,
    picker: !phone || path === "/" || path === "/projects",
    footer: phone && !/\/(terminals|sessions|browser)\//.test(path),
  };
}

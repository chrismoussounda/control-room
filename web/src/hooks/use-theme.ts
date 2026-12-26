import { useEffect, useState } from "react";
import {
  applyTheme,
  nextTheme,
  readTheme,
  saveTheme,
  systemDarkQuery,
} from "@/lib/theme";

export function useTheme() {
  const [theme, setTheme] = useState(readTheme);

  useEffect(() => {
    applyTheme(theme);
    if (theme !== "system") return;
    const system = systemDarkQuery();
    const follow = () => applyTheme("system");
    system?.addEventListener("change", follow);
    return () => system?.removeEventListener("change", follow);
  }, [theme]);

  function cycle() {
    const next = nextTheme(theme);
    saveTheme(next);
    setTheme(next);
  }

  return { theme, cycle };
}

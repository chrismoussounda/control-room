import { beforeEach, describe, expect, it } from "vitest";
import { applyTheme, isDark, nextTheme, readTheme, saveTheme } from "./theme";

beforeEach(() => {
  localStorage.clear();
  document.documentElement.classList.remove("dark");
});

describe("theme", () => {
  it("follows the system until the user chooses", () => {
    expect(readTheme()).toBe("system");
    expect(isDark("system", true)).toBe(true);
    expect(isDark("system", false)).toBe(false);
    expect(isDark("light", true)).toBe(false);
    expect(isDark("dark", false)).toBe(true);
  });

  it("remembers the choice and ignores a value it does not know", () => {
    saveTheme("dark");
    expect(readTheme()).toBe("dark");
    localStorage.setItem("regie.theme", "sepia");
    expect(readTheme()).toBe("system");
  });

  it("cycles through system, light and dark", () => {
    expect(nextTheme("system")).toBe("light");
    expect(nextTheme("light")).toBe("dark");
    expect(nextTheme("dark")).toBe("system");
  });

  it("marks the page as dark", () => {
    applyTheme("dark");
    expect(document.documentElement.classList.contains("dark")).toBe(true);
    applyTheme("light");
    expect(document.documentElement.classList.contains("dark")).toBe(false);
  });
});

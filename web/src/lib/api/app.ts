const loadedScript = () =>
  document.querySelector('script[type="module"][src]')?.getAttribute("src");

export const appApi = {
  // A build names its script after its content: another name is another version.
  async outdated(): Promise<boolean> {
    const loaded = loadedScript();
    if (!loaded) return false;
    const response = await fetch(new URL("/", window.location.origin), {
      cache: "no-cache",
    });
    if (!response.ok) return false;
    return !(await response.text()).includes(`src="${loaded}"`);
  },
};

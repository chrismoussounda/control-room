const pages = ["/", "/projects", "/machines", "/login"];

export const coveredByTopBar = (path: string) =>
  pages.includes(path.replace(/(.)\/+$/, "$1"));

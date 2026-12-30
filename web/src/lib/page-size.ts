export type PageSize = { width: number; height: number };

// The limits of the shared browser.
const least = 240;
const most = 2560;

export const presets = {
  phone: { width: 390, height: 844 },
  tablet: { width: 820, height: 1180 },
  computer: { width: 1280, height: 800 },
} satisfies Record<string, PageSize>;

export const sizeLabel = ({ width, height }: PageSize) =>
  `${width} × ${height}`;

export function pageSize(width: number, height: number): PageSize | undefined {
  const fits = (side: number) =>
    Number.isInteger(side) && side >= least && side <= most;
  return fits(width) && fits(height) ? { width, height } : undefined;
}

export function nearestSize(width: number, height: number): PageSize {
  const within = (side: number) =>
    Math.min(most, Math.max(least, Math.round(side)));
  return { width: within(width), height: within(height) };
}

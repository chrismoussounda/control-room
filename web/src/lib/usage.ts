import type { Usage } from "./usage-schema";

export type Share = {
  of: "handoff" | "context" | "fiveHour" | "week";
  percent: number;
  resetsAt?: Date;
};

const pressingFrom = 80;

export function sharesOf(usage: Usage): Share[] {
  const { tokens, window, handoffAt, limits } = usage;
  const most = handoffAt || window;
  return [
    ...(most > 0
      ? [
          {
            of: handoffAt ? ("handoff" as const) : ("context" as const),
            percent: Math.round((100 * tokens) / most),
          },
        ]
      : []),
    ...(
      [
        ["fiveHour", limits.fiveHour],
        ["week", limits.sevenDay],
      ] as const
    ).flatMap(([of, known]) =>
      known
        ? [{ of, percent: Math.round(known.used), resetsAt: known.resetsAt }]
        : [],
    ),
  ];
}

export function mostPressing(shares: Share[]): Share | undefined {
  return shares.reduce<Share | undefined>(
    (most, share) => (most && most.percent >= share.percent ? most : share),
    undefined,
  );
}

export const isPressing = ({ percent }: Share) => percent >= pressingFrom;

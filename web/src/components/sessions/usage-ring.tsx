import { Dialog } from "@base-ui/react/dialog";
import { X } from "lucide-react";
import { useTranslation } from "react-i18next";
import { useNow } from "@/hooks/use-now";
import { useUsage } from "@/hooks/use-usage";
import { clockTime, dayAndTime, thousands } from "@/lib/format";
import { isPressing } from "@/lib/usage";
import { cn } from "@/lib/utils";

const radius = 9;
const around = 2 * Math.PI * radius;

function Ring({ percent }: { percent: number }) {
  return (
    <svg aria-hidden viewBox="0 0 24 24" className="size-6 -rotate-90">
      <circle
        cx="12"
        cy="12"
        r={radius}
        fill="none"
        strokeWidth="4"
        className="stroke-border"
      />
      <circle
        cx="12"
        cy="12"
        r={radius}
        fill="none"
        stroke="currentColor"
        strokeWidth="4"
        strokeDasharray={`${(around * Math.min(percent, 100)) / 100} ${around}`}
      />
    </svg>
  );
}

export function UsageRing({
  machineId,
  sessionId,
}: {
  machineId: string;
  sessionId: string;
}) {
  const { t, i18n } = useTranslation();
  const now = useNow(60_000);
  const usage = useUsage(machineId, sessionId);
  if (!usage) return null;
  const { most, shares, cacheUntil } = usage;
  const facts = [
    ["profile", usage.profile],
    ["model", [usage.model, usage.effort].filter(Boolean).join(" · ")],
    [
      "cache",
      cacheUntil && cacheUntil > now
        ? t("conversation.usage.warm", {
            time: clockTime(cacheUntil, i18n.language),
          })
        : t("conversation.usage.cold"),
    ],
  ] as const;

  return (
    <Dialog.Root>
      <Dialog.Trigger
        aria-label={t("conversation.usage.open", {
          what: t(`conversation.usage.${most.of}`),
          percent: most.percent,
        })}
        className={cn(
          "flex min-h-11 items-center gap-2 text-sm",
          isPressing(most)
            ? "font-semibold text-primary"
            : "text-muted-foreground",
        )}
      >
        <Ring percent={most.percent} />
        {most.percent} %
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-40 bg-black/40" />
        <Dialog.Popup className="fixed inset-x-0 bottom-0 z-50 border-t border-rule bg-background px-4 pb-6 outline-none md:inset-x-auto md:right-4 md:bottom-4 md:w-96 md:border">
          <div className="flex items-center justify-between border-b border-rule">
            <Dialog.Title className="font-heading text-lg font-semibold">
              {t("conversation.usage.title")}
            </Dialog.Title>
            <Dialog.Close
              aria-label={t("conversation.usage.close")}
              className="-mr-3 grid size-11 place-items-center"
            >
              <X aria-hidden />
            </Dialog.Close>
          </div>
          <ul>
            {shares.map((share) => (
              <li key={share.of} className="border-b py-3">
                <div className="flex justify-between gap-3">
                  <span>{t(`conversation.usage.${share.of}`)}</span>
                  <span
                    className={cn(
                      "font-mono",
                      isPressing(share) && "font-semibold text-primary",
                    )}
                  >
                    {share.percent} %
                  </span>
                </div>
                <div aria-hidden className="mt-2 h-1.5 bg-border">
                  <div
                    className={cn(
                      "h-full",
                      isPressing(share) ? "bg-primary" : "bg-foreground/60",
                    )}
                    style={{ width: `${Math.min(share.percent, 100)}%` }}
                  />
                </div>
                <p className="pt-1 text-sm text-muted-foreground">
                  {share.resetsAt
                    ? t("conversation.usage.resets", {
                        time: (share.of === "week" ? dayAndTime : clockTime)(
                          share.resetsAt,
                          i18n.language,
                        ),
                      })
                    : t("conversation.usage.tokens", {
                        tokens: thousands(usage.tokens),
                        most: thousands(usage.handoffAt || usage.window),
                      })}
                </p>
              </li>
            ))}
          </ul>
          <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 pt-3 text-sm">
            {facts.map(([name, value]) => (
              <div key={name} className="contents">
                <dt className="text-muted-foreground">
                  {t(`conversation.usage.${name}`)}
                </dt>
                <dd className="text-right break-words">{value}</dd>
              </div>
            ))}
          </dl>
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

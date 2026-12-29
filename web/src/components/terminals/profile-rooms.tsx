import { useTranslation } from "react-i18next";
import { clockTime, dayAndTime } from "@/lib/format";
import type { ProfileRoom } from "@/lib/profile-room";

type Props = { machine?: string; rooms: ProfileRoom[] };

export function ProfileRooms({ machine, rooms }: Props) {
  const { t, i18n } = useTranslation();
  if (rooms.length === 0) return null;
  return (
    <div className="col-span-2 mt-2 font-sans text-sm text-muted-foreground md:basis-full">
      {machine && (
        <p aria-hidden className="mb-1 font-semibold text-foreground">
          {machine}
        </p>
      )}
      <ul
        aria-label={
          machine
            ? t("terminals.room.titleOn", { machine })
            : t("terminals.room.title")
        }
        className="grid gap-2 md:grid-cols-[repeat(4,auto)_1fr] md:gap-x-6 md:gap-y-1"
      >
        {rooms.map((room) => (
          <li
            key={room.profile}
            className="flex flex-wrap gap-x-3 md:col-span-full md:grid md:grid-cols-subgrid"
          >
            <span className="font-mono text-foreground">{room.profile}</span>
            <span className="empty:hidden max-md:order-last max-md:basis-full md:empty:block">
              {[
                room.fiveHour !== undefined &&
                  t("terminals.room.fiveHour", { left: room.fiveHour }),
                room.fiveHourReset &&
                  t("terminals.room.reset", {
                    time: clockTime(room.fiveHourReset, i18n.language),
                  }),
              ]
                .filter(Boolean)
                .join(", ")}
            </span>
            <span className="empty:hidden max-md:order-last max-md:basis-full md:empty:block">
              {[
                room.week !== undefined &&
                  t("terminals.room.week", { left: room.week }),
                room.weekReset &&
                  t("terminals.room.resetOn", {
                    time: dayAndTime(room.weekReset, i18n.language),
                  }),
              ]
                .filter(Boolean)
                .join(", ")}
            </span>
            <span className="empty:hidden max-md:order-last max-md:basis-full md:empty:block">
              {room.working > 0 &&
                t("terminals.room.working", { count: room.working })}
            </span>
            {room.best && (
              <strong className="font-semibold text-foreground">
                {t("terminals.room.best")}
              </strong>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
}

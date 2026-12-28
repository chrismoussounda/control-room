import { useTranslation } from "react-i18next";
import { clockTime } from "@/lib/format";
import type { ProfileRoom } from "@/lib/profile-room";

export function ProfileRooms({ rooms }: { rooms: ProfileRoom[] }) {
  const { t, i18n } = useTranslation();
  if (rooms.length === 0) return null;
  return (
    <ul
      aria-label={t("terminals.room.title")}
      className="col-span-2 mt-2 grid gap-2 font-sans text-sm text-muted-foreground md:basis-full md:grid-cols-[repeat(3,auto)_1fr] md:gap-x-6 md:gap-y-1"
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
            {room.week !== undefined &&
              t("terminals.room.week", { left: room.week })}
          </span>
          {room.best && (
            <strong className="font-semibold text-foreground">
              {t("terminals.room.best")}
            </strong>
          )}
        </li>
      ))}
    </ul>
  );
}

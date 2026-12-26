import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import { waitingCount } from "@/lib/session-order";
import { useSessions } from "./use-sessions";

// A background tab shows how many sessions wait for the user.
export function useTabTitle() {
  const { t } = useTranslation();
  const sessions = useSessions();
  // A failed refresh keeps the last list, which may no longer be true.
  const waiting = sessions.isError ? 0 : waitingCount(sessions.data);

  useEffect(() => {
    const name = t("app.name");
    document.title = waiting > 0 ? `(${waiting}) ${name}` : name;
  }, [t, waiting]);
}

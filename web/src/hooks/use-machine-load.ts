import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { machinesApi } from "@/lib/api";
import { folderName, size } from "@/lib/format";
import { queryKeys } from "@/lib/query-keys";
import { useChannelStore } from "@/stores/channel";
import { useNow } from "./use-now";

const refreshEvery = 10_000;
const staleAfter = 3 * refreshEvery;
const lowDisk = 10 * 1024 ** 3;
const sessionsShown = 5;

export function useMachineLoad(machine: string) {
  const { t, i18n } = useTranslation();
  const open = useChannelStore((state) => state.sessions[machine]);
  const now = useNow(refreshEvery);
  const { data, dataUpdatedAt, isError } = useQuery({
    queryKey: queryKeys.load(machine),
    queryFn: () => machinesApi.load(machine),
    refetchInterval: refreshEvery,
  });
  // Figures that are no longer refreshed would pass for the room left now. Without a network the
  // refresh is put off and does not fail, so their age counts too.
  if (!data || isError || now.getTime() - dataUpdatedAt > staleAfter)
    return undefined;

  const sizeLabel = (bytes: number) => {
    const { value, unit } = size(bytes, i18n.language);
    return t(`machines.load.size.${unit}`, { value });
  };
  const roomLabel = ({ free, total }: { free: number; total: number }) =>
    t("machines.load.room", { free: sizeLabel(free), total: sizeLabel(total) });

  return {
    memory: roomLabel(data.memory),
    disk: roomLabel(data.disk),
    diskLow: data.disk.free < lowDisk,
    sessions: data.sessions
      .flatMap(({ id, memory, program }) => {
        const session = open?.find((session) => session.id === id);
        if (!session) return [];
        const folder = folderName(session.cwd);
        return [
          {
            id,
            params: { machineId: machine, id },
            name: session.name || folder,
            folder:
              session.name && folder !== session.name ? folder : undefined,
            memory: sizeLabel(memory),
            program,
          },
        ];
      })
      .slice(0, sessionsShown),
  };
}

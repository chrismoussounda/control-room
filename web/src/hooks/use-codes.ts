import { useMutation } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { authApi, machinesApi } from "@/lib/api";
import { clockTime, enrolCommand } from "@/lib/format";

export function useCodes() {
  const { i18n } = useTranslation();
  const machine = useMutation({ mutationFn: machinesApi.enrolCode });
  const device = useMutation({ mutationFn: authApi.deviceCode });

  const shown = (request: typeof machine) => ({
    ask: () => request.mutate(),
    isPending: request.isPending,
    failed: request.isError,
    code: request.data?.code,
    validUntil:
      request.data && clockTime(request.data.expiresAt, i18n.language),
  });

  return {
    machine: {
      ...shown(machine),
      command:
        machine.data && enrolCommand(window.location.origin, machine.data.code),
    },
    device: shown(device),
  };
}

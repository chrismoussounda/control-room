import { useTranslation } from "react-i18next";
import { useMachineScope } from "@/hooks/use-machines";

const all = "";

export function MachinePicker() {
  const { t } = useTranslation();
  const { machines, selected, several, select } = useMachineScope();

  if (!several) return null;

  return (
    <select
      aria-label={t("machines.shown")}
      className="h-11 w-full border-0 border-rule bg-transparent text-base outline-none focus-visible:border-b-2 focus-visible:border-primary md:w-auto md:max-w-44 md:border-b md:px-1 md:text-sm"
      value={selected?.id ?? all}
      onChange={(event) => select(event.target.value || null)}
    >
      <option value={all}>{t("machines.all")}</option>
      {machines.map((machine) => (
        <option key={machine.id} value={machine.id}>
          {machine.online
            ? machine.name
            : t("machines.offlineName", { name: machine.name })}
        </option>
      ))}
    </select>
  );
}

import { useTranslation } from "react-i18next";
import { CopyButton } from "@/components/layout/copy-button";
import { useCodes } from "@/hooks/use-codes";
import { CodeRequest } from "./code-request";

export function EnrolPanel() {
  const { t } = useTranslation();
  const { machine, device } = useCodes();

  return (
    <>
      <CodeRequest
        label={t("machines.enrol")}
        hint={t("machines.enrolHint")}
        {...machine}
      >
        <p className="basis-full text-sm text-muted-foreground">
          {t("machines.run")}{" "}
          <code className="font-mono text-foreground select-all">
            {machine.command}
          </code>
          {machine.command && (
            <CopyButton text={machine.command} className="align-middle" />
          )}
        </p>
      </CodeRequest>
      <CodeRequest
        label={t("machines.addDevice")}
        hint={t("machines.addDeviceHint")}
        {...device}
      >
        <p className="basis-full text-sm text-muted-foreground">
          {t("machines.deviceRun")}
        </p>
      </CodeRequest>
    </>
  );
}

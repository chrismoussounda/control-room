import { StatusBadge } from "@/components/sessions/status-badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { useSessionsTable } from "@/hooks/use-sessions-table";

const inHeader = new Set(["name", "status"]);

export function SessionsCards({
  table,
}: {
  table: ReturnType<typeof useSessionsTable>;
}) {
  return (
    <ul className="flex flex-col gap-3">
      {table.getRowModel().rows.map((row) => (
        <li key={row.id}>
          <Card>
            <CardHeader className="flex flex-row items-center justify-between gap-3">
              <CardTitle className="min-w-0 text-base break-words">
                {row.original.name}
              </CardTitle>
              {row
                .getAllCells()
                .filter((cell) => cell.column.id === "status")
                .map((cell) => (
                  <StatusBadge key={cell.id} status={row.original.status}>
                    <table.FlexRender cell={cell} />
                  </StatusBadge>
                ))}
            </CardHeader>
            <CardContent>
              <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-base">
                {row
                  .getAllCells()
                  .filter((cell) => !inHeader.has(cell.column.id))
                  .map((cell) => (
                    <div key={cell.id}>
                      <dt className="text-sm text-muted-foreground">
                        {String(cell.column.columnDef.header)}
                      </dt>
                      <dd className="break-words">
                        <table.FlexRender cell={cell} />
                      </dd>
                    </div>
                  ))}
              </dl>
            </CardContent>
          </Card>
        </li>
      ))}
    </ul>
  );
}

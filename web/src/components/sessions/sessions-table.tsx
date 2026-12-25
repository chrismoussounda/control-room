import { StatusBadge } from "@/components/sessions/status-badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import type { useSessionsTable } from "@/hooks/use-sessions-table";

export function SessionsTable({
  table,
}: {
  table: ReturnType<typeof useSessionsTable>;
}) {
  return (
    <Table className="text-base">
      <TableHeader>
        {table.getHeaderGroups().map((group) => (
          <TableRow key={group.id}>
            {group.headers.map((header) => (
              <TableHead key={header.id} className="h-12 px-4">
                <table.FlexRender header={header} />
              </TableHead>
            ))}
          </TableRow>
        ))}
      </TableHeader>
      <TableBody>
        {table.getRowModel().rows.map((row) => (
          <TableRow key={row.id}>
            {row.getAllCells().map((cell) => (
              <TableCell key={cell.id} className="h-14 px-4">
                {cell.column.id === "status" ? (
                  <StatusBadge status={row.original.status}>
                    <table.FlexRender cell={cell} />
                  </StatusBadge>
                ) : (
                  <table.FlexRender cell={cell} />
                )}
              </TableCell>
            ))}
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}

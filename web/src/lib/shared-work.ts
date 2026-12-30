import { groupOf } from "./session-order";
import type { Session } from "./session-schema";

type Placed = { machine: string; session: Session };

export interface SharedWork {
  kind: "folder" | "branch";
  others: Placed[];
  // Both sides are at work, not only one.
  clash: boolean;
}

const atWork = ({ session }: Placed) => groupOf(session.status) !== "idle";

const folderOf = ({ session }: Placed) => session.checkout?.root ?? session.cwd;

function kindOf(a: Placed, b: Placed): SharedWork["kind"] | undefined {
  const [here, there] = [a.session.checkout, b.session.checkout];
  if (a.machine === b.machine && folderOf(a) === folderOf(b)) return "folder";
  return here?.repository &&
    here.branch &&
    here.repository === there?.repository &&
    here.branch === there.branch
    ? "branch"
    : undefined;
}

export function sharedWork(own: Placed, all: Placed[]): SharedWork[] {
  // A session can be open twice: it does not share its work with itself.
  const others = all.filter(
    (other) =>
      other.session.id !== own.session.id && (atWork(own) || atWork(other)),
  );
  return (["folder", "branch"] as const)
    .map((kind) => {
      const sharing = others.filter((other) => kindOf(own, other) === kind);
      return {
        kind,
        others: sharing,
        clash: atWork(own) && sharing.some(atWork),
      };
    })
    .filter((shared) => shared.others.length > 0);
}

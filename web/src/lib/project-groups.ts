import type { Project, Pull } from "./project-schema";

export interface ProjectPlace extends Project {
  machine: { id: string; name: string };
  pulls: Pull[];
  open: number;
}

export interface ProjectGroup {
  name: string;
  places: ProjectPlace[];
  pulls: Pull[];
  open: number;
}

const repositoriesIn = ({ repositories }: Project) =>
  repositories.map(({ name }) => name).filter(Boolean);

function isSame(a: Project, b: Project) {
  if (a.name !== b.name) return false;
  const [mine, theirs] = [repositoriesIn(a), repositoriesIn(b)];
  return (
    mine.length === 0 ||
    theirs.length === 0 ||
    mine.some((name) => theirs.includes(name))
  );
}

export function groupProjects(places: ProjectPlace[]): ProjectGroup[] {
  const groups: ProjectPlace[][] = [];
  const newestFirst = places.toSorted(
    (a, b) => b.handoffAt.getTime() - a.handoffAt.getTime(),
  );
  for (const place of newestFirst) {
    const group = groups.find((others) =>
      others.every((other) => isSame(other, place)),
    );
    if (group) group.push(place);
    else groups.push([place]);
  }
  return groups.map((group) => ({
    name: group[0].name,
    places: group,
    pulls: [
      ...new Map(
        group.flatMap(({ pulls }) => pulls).map((pull) => [pull.url, pull]),
      ).values(),
    ],
    open: group.reduce((sum, { open }) => sum + open, 0),
  }));
}

import { expect, it } from "vitest";
import { groupProjects, type ProjectPlace } from "./project-groups";

const place = (
  machine: string,
  name: string,
  repository: string,
  minute: number,
): ProjectPlace => ({
  name,
  folder: name,
  handoffAt: new Date(minute * 60_000),
  repositories: [{ folder: "", name: repository, branch: "main" }],
  machine: { id: machine, name: machine },
  pulls: [
    {
      repository,
      number: 1,
      title: "x",
      url: `https://x/${repository}`,
      draft: false,
    },
  ],
  open: 1,
});

it("lists a project of two machines once, the newest place first", () => {
  const groups = groupProjects([
    place("desk", "shop", "me/shop", 1),
    place("cloud", "shop", "me/shop", 2),
    place("desk", "notes", "me/notes", 3),
  ]);
  expect(groups.map(({ name }) => name)).toEqual(["notes", "shop"]);
  expect(groups[1].places.map(({ machine }) => machine.id)).toEqual([
    "cloud",
    "desk",
  ]);
  expect(groups[1].pulls).toHaveLength(1);
  expect(groups[1].open).toBe(2);
});

it("keeps two projects apart when only their folder has the same name", () => {
  expect(
    groupProjects([
      place("desk", "app", "me/one", 1),
      place("cloud", "app", "me/two", 2),
    ]),
  ).toHaveLength(2);
});

import { expect, it } from "vitest";
import { pullsOf, sessionsOf } from "./project-links";
import type { Project, Pull } from "./project-schema";
import type { Session } from "./session-schema";

const project = (names: string[]): Project => ({
  name: "shop",
  folder: "C:\\work\\shop",
  handoffAt: new Date(0),
  repositories: names.map((name) => ({ name, folder: "", branch: "main" })),
});
const pull = (repository: string) => ({ repository }) as Pull;
const session = (cwd: string) => ({ cwd }) as Session;

it("gives a project the pull requests of all its repositories", () => {
  const pulls = [pull("acme/shop"), pull("acme/api"), pull("acme/other")];
  expect(pullsOf(project(["acme/shop", "acme/api"]), pulls)).toEqual(
    pulls.slice(0, 2),
  );
});

it("does not take a repository without a name for any other", () => {
  expect(pullsOf(project([""]), [pull("")])).toEqual([]);
});

it("finds the sessions open in the folder of a project or under it", () => {
  const here = [session("c:/work/Shop/"), session("C:\\work\\shop\\web")];
  const elsewhere = [session("C:\\work\\shop-old"), session("C:\\work")];
  expect(sessionsOf(project([]), [...here, ...elsewhere])).toEqual(here);
});

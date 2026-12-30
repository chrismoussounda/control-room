import { expect, it } from "vitest";
import { nodeText } from "./node-text";

it("joins the texts of a tree in their order", () => {
  const text = (value: string) => ({ type: "text", value });
  expect(
    nodeText({
      children: [text("go "), { children: [text("test"), text("\n")] }, {}],
    }),
  ).toBe("go test\n");
  expect(nodeText(undefined)).toBe("");
});

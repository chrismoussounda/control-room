import { afterEach, expect, it, vi } from "vitest";
import { watchComposition } from "./terminal-composition";

const compose = (field: HTMLTextAreaElement, letters: string) => {
  field.dispatchEvent(new CompositionEvent("compositionstart"));
  field.dispatchEvent(
    new CompositionEvent("compositionupdate", { data: letters }),
  );
};

function field() {
  const textarea = document.body.appendChild(
    document.createElement("textarea"),
  );
  textarea.focus();
  const seen: string[] = [];
  for (const type of ["keydown", "blur", "focus"])
    textarea.addEventListener(type, () => seen.push(type));
  return { textarea, seen };
}

afterEach(() => {
  vi.useRealTimers();
  document.body.replaceChildren();
});

it("sends the word being composed before it leaves the field and comes back", () => {
  const { textarea, seen } = field();
  const composition = watchComposition(textarea, () => false);
  const ending: boolean[] = [];
  for (const type of ["keydown", "blur", "focus"])
    textarea.addEventListener(type, () => ending.push(composition.isEnding()));
  compose(textarea, "pro");

  composition.finish();

  expect(ending).toEqual([false, true, true]);
  expect(composition.isEnding()).toBe(false);
  expect(seen).toEqual(["keydown", "blur", "focus"]);
  expect(textarea).toHaveFocus();
});

it("leaves the field alone when no word is being composed", () => {
  const { textarea, seen } = field();
  const composition = watchComposition(textarea, () => false);
  composition.finish();
  compose(textarea, "pro");
  textarea.dispatchEvent(new CompositionEvent("compositionend"));
  composition.finish();

  expect(seen).toEqual([]);
});

it("drops the word when its letters were taken", () => {
  vi.useFakeTimers();
  const { textarea, seen } = field();
  const taken = vi.fn(() => true);
  watchComposition(textarea, taken);
  compose(textarea, "r");
  vi.runAllTimers();

  expect(taken).toHaveBeenCalledWith("r");
  expect(seen).toEqual(["blur", "focus"]);
});

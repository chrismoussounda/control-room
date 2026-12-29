import { afterEach, expect, it, vi } from "vitest";
import { blurWithKeyboard } from "./touch-keyboard";

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.replaceChildren();
});

function resize(width: number, height: number) {
  vi.stubGlobal("innerWidth", width);
  vi.stubGlobal("innerHeight", height);
  window.dispatchEvent(new Event("resize"));
}

function focusedField() {
  resize(390, 800);
  const field = document.createElement("textarea");
  document.body.append(field);
  field.focus();
  return field;
}

it("leaves the field when the keyboard goes away", () => {
  const field = focusedField();
  const watch = blurWithKeyboard(field);

  resize(390, 450);
  expect(field).toHaveFocus();
  resize(390, 800);
  expect(field).not.toHaveFocus();
  watch.dispose();
});

it("keeps the field when the phone turns or its address bar hides", () => {
  const field = focusedField();
  const watch = blurWithKeyboard(field);

  resize(390, 856);
  resize(800, 360);
  resize(390, 856);

  expect(field).toHaveFocus();
  watch.dispose();
});

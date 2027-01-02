import { fireEvent } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { elementArea } from "./scroll-area";

function box({ height = 1000, shown = 400, top = 0 } = {}) {
  const element = document.createElement("div");
  Object.defineProperties(element, {
    scrollHeight: { value: height },
    clientHeight: { value: shown },
  });
  element.scrollTop = top;
  return element;
}

test("measures and moves the element, not the window", () => {
  const element = box({ top: 100 });
  const area = elementArea(element);

  expect(area.height()).toBe(1000);
  expect(area.end()).toBe(500);
  area.scrollBy(50);
  expect(element.scrollTop).toBe(150);
  area.scrollTo(600);
  expect(element.scrollTop).toBe(600);
});

test("tells a scroll and a tool call that opens, until it is stopped", () => {
  const element = box();
  const details = element.appendChild(document.createElement("details"));
  const scroll = vi.fn();
  const stop = elementArea(element).watch({ scroll, resize: () => {} });

  fireEvent.scroll(element);
  fireEvent(details, new Event("toggle"));
  expect(scroll).toHaveBeenCalledTimes(2);

  stop();
  fireEvent.scroll(element);
  expect(scroll).toHaveBeenCalledTimes(2);
});

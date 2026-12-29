import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { watchTouchScroll } from "./touch-scroll";

let element: HTMLElement;
let rows: number[];
let watch: { dispose(): void };

beforeEach(() => {
  vi.useFakeTimers();
  element = document.createElement("div");
  rows = [];
  watch = watchTouchScroll(
    element,
    () => 20,
    (count) => rows.push(count),
  );
});

afterEach(() => {
  watch.dispose();
  vi.useRealTimers();
});

function touch(type: string, time: number, ...ys: number[]) {
  const event = new Event(type, { cancelable: true });
  Object.defineProperties(event, {
    timeStamp: { value: time },
    touches: { value: ys.map((y) => ({ clientX: 0, clientY: y })) },
  });
  element.dispatchEvent(event);
  return event;
}

const total = () => rows.reduce((sum, count) => sum + count, 0);

it("scrolls back by the rows a finger moves down over", () => {
  touch("touchstart", 0, 100);
  touch("touchmove", 100, 130);
  expect(touch("touchmove", 200, 160).defaultPrevented).toBe(true);
  touch("touchend", 400);
  vi.advanceTimersByTime(2000);
  expect(total()).toBe(-3);
});

it("goes on after a quick movement, until a finger comes back", () => {
  touch("touchstart", 0, 300);
  touch("touchmove", 16, 260);
  touch("touchmove", 32, 220);
  touch("touchend", 40);
  expect(total()).toBeGreaterThanOrEqual(4);
  vi.advanceTimersByTime(200);
  const gliding = total();
  expect(gliding).toBeGreaterThan(5);
  touch("touchstart", 300, 200);
  vi.advanceTimersByTime(1000);
  expect(total()).toBe(gliding);
});

it("leaves a movement of two fingers alone", () => {
  touch("touchstart", 0, 100, 200);
  expect(touch("touchmove", 50, 200, 300).defaultPrevented).toBe(false);
  expect(rows).toEqual([]);
});

import { expect, it } from "vitest";
import { orderedLayout } from "./layout";
it("preserves saved order and hidden cards while appending new cards once", () => {
  const layout = orderedLayout(
    [
      { cardId: "devices", visible: false },
      { cardId: "today", visible: true },
      { cardId: "devices", visible: true },
      { cardId: "retired", visible: true },
    ],
    "simple",
  );
  expect(layout.map((c) => c.cardId)).toEqual([
    "devices",
    "today",
    "moment",
    "battery",
    "month",
    "batteryFit",
  ]);
  expect(layout[0]?.visible).toBe(false);
  expect(layout.at(-1)?.visible).toBe(false);
  expect(orderedLayout([], "analysis").at(-1)?.visible).toBe(true);
});

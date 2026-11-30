import type { Preferences } from "../api/client";
export const cardIds = [
  "today",
  "moment",
  "battery",
  "month",
  "devices",
  "batteryFit",
] as const;
// Stored array order is also DOM, keyboard and screen-reader order.
export function orderedLayout(
  saved: Preferences["homeLayout"],
  mode: Preferences["displayMode"],
) {
  const known = saved.filter(
    (c, i) =>
      cardIds.some((id) => id === c.cardId) &&
      saved.findIndex((other) => other.cardId === c.cardId) === i,
  );
  return [
    ...known,
    ...cardIds
      .filter((id) => !known.some((c) => c.cardId === id))
      .map((cardId) => ({
        cardId,
        visible: cardId !== "batteryFit" || mode !== "simple",
      })),
  ];
}

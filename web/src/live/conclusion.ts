import type { components } from "../api/gen/schema";
export type Conclusion = components["schemas"]["Conclusion"];

// Presentation only: every amount and percentage comes from the response.
export function conclusionText(
  conclusion: Conclusion | undefined,
  locale: string,
  translate: (key: string, values: Record<string, string>) => string,
): string {
  if (!conclusion || conclusion.key === "history.unavailable") return "";
  const formatter = new Intl.NumberFormat(locale, { maximumFractionDigits: 1 });
  const values = Object.fromEntries(
    Object.entries(conclusion.values).map(([key, value]) => [
      key,
      formatter.format(value),
    ]),
  );
  return translate(conclusion.key, values);
}

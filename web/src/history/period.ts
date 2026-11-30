import type { components } from "../api/gen/schema";
export type Period = components["schemas"]["Period"];
export const periods: Period[] = ["day", "week", "month", "year"];
export function today() {
  return new Intl.DateTimeFormat("sv-SE", {
    timeZone: "Europe/Berlin",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(new Date());
}
export function validDate(value: unknown): value is string {
  return (
    typeof value === "string" &&
    /^\d{4}-\d{2}-\d{2}$/.test(value) &&
    !Number.isNaN(Date.parse(value)) &&
    new Date(value).toISOString().slice(0, 10) === value &&
    value >= "2000-01-01"
  );
}
export function anchor(date: string, period: Period) {
  const d = new Date(date + "T12:00:00Z");
  if (period === "week")
    d.setUTCDate(d.getUTCDate() - ((d.getUTCDay() + 6) % 7));
  if (period === "month" || period === "year") d.setUTCDate(1);
  if (period === "year") d.setUTCMonth(0);
  return d.toISOString().slice(0, 10);
}
export function shift(
  date: string,
  period: Period,
  by: number,
  previousYear = false,
) {
  const d = new Date(anchor(date, period) + "T12:00:00Z");
  if (previousYear) {
    const month = d.getUTCMonth();
    d.setUTCFullYear(d.getUTCFullYear() + by);
    if (d.getUTCMonth() !== month) d.setUTCDate(0);
  } else if (period === "year") d.setUTCFullYear(d.getUTCFullYear() + by);
  else if (period === "month") d.setUTCMonth(d.getUTCMonth() + by);
  else d.setUTCDate(d.getUTCDate() + by * (period === "week" ? 7 : 1));
  return d.toISOString().slice(0, 10);
}

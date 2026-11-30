export type Unit = "kW" | "kWh" | "EUR" | "%" | "W" | "Wh";
export function formatValue(value: number, unit: Unit, locale: string): string {
  if (unit === "W") return formatValue(value / 1000, "kW", locale);
  if (unit === "Wh") return formatValue(value / 1000, "kWh", locale);
  const magnitude = Math.abs(value);
  const digits = unit === "kW" || (unit === "kWh" && magnitude < 10) ? 1 : 0;
  const number = new Intl.NumberFormat(locale, {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  }).format(magnitude);
  return `${number} ${unit === "EUR" ? "€" : unit}`;
}
export function formatTime(
  value: string,
  locale: string,
  timeZone: string,
): string {
  return new Intl.DateTimeFormat(locale, {
    hour: "numeric",
    minute: "2-digit",
    timeZone,
  }).format(new Date(value));
}

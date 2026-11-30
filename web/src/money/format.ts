// Rounding is presentation only. The API's exact decimal string is kept intact.
export function formatEuro(value: string, locale: string): string {
  return new Intl.NumberFormat(locale, {
    style: "currency",
    currency: "EUR",
    maximumFractionDigits: 0,
    minimumFractionDigits: 0,
  }).format(Number(value));
}

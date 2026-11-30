// Values below one are interpreted as euros; all other values as cents.
// This parses user configuration only. Energy/money calculations stay on the server.
export function parsePrice(input: string): string | undefined | null {
  const value = input.trim().replace(",", ".");
  if (!value) return undefined;
  if (!/^\d{1,7}(\.\d{1,2})?$/.test(value)) return null;
  const [whole = "0", fraction = ""] = value.split(".");
  let hundredths = BigInt(whole) * 100n + BigInt((fraction + "00").slice(0, 2));
  if (hundredths > 0n && hundredths < 100n) hundredths *= 100n;
  if (hundredths > 100000000n) return null;
  return `${hundredths / 100n}.${String(hundredths % 100n).padStart(2, "0")}`;
}
export function localMidnight(date: string): string | undefined {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) return;
  const noon = new Date(`${date}T12:00:00Z`);
  if (Number.isNaN(noon.getTime()) || noon.toISOString().slice(0, 10) !== date)
    return;
  const offset = new Intl.DateTimeFormat("en", {
    timeZone: "Europe/Berlin",
    timeZoneName: "longOffset",
  })
    .formatToParts(new Date(`${date}T00:00:00Z`))
    .find((p) => p.type === "timeZoneName")?.value;
  return new Date(
    `${date}T00:00:00${offset?.replace("GMT", "") || "+00:00"}`,
  ).toISOString();
}

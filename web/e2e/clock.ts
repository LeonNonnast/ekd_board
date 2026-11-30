// A completed day supplies native energy intervals even when the real clock has
// just crossed midnight or a month boundary. Date is fixed; timers keep running.
export function readingDate(): Date {
  const date = new Date(Date.now() - 36 * 60 * 60 * 1000);
  date.setUTCHours(12, 0, 0, 0);
  return date;
}

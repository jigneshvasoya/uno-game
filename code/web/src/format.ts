// Times and dates as DES-002 shows them.

/** "12 min 8 s", "45 s", "1 h 5 min". */
export function duration(ms: number): string {
  const s = Math.floor(ms / 1000);
  if (s < 60) return `${s} s`;
  const m = Math.floor(s / 60);
  if (m < 60) return `${m} min ${s % 60} s`;
  return `${Math.floor(m / 60)} h ${m % 60} min`;
}

/** Whole minutes, for the table's bar: "8 min". */
export function minutes(ms: number): string {
  const m = Math.floor(ms / 60000);
  return m < 1 ? "less than a minute" : `${m} min`;
}

export function maybeDuration(ms: number | null): string {
  return ms === null ? "Not reached" : duration(ms);
}

/** "Dec 15, 9:42 PM", in the browser's time zone. */
export function shortDate(iso: string): string {
  const d = new Date(iso);
  return (
    d.toLocaleDateString("en-US", { month: "short", day: "numeric" }) +
    ", " +
    d.toLocaleTimeString("en-US", { hour: "numeric", minute: "2-digit" })
  );
}

/** "December 15, 2026, 9:42 PM". */
export function longDate(iso: string): string {
  const d = new Date(iso);
  return (
    d.toLocaleDateString("en-US", { month: "long", day: "numeric", year: "numeric" }) +
    ", " +
    d.toLocaleTimeString("en-US", { hour: "numeric", minute: "2-digit" })
  );
}

export function ordinal(n: number): string {
  const s = ["th", "st", "nd", "rd"];
  const v = n % 100;
  return n + (s[(v - 20) % 10] || s[v] || s[0]);
}

export function names(list: string[]): string {
  if (list.length <= 1) return list.join("");
  return list.slice(0, -1).join(", ") + " and " + list[list.length - 1];
}

/** "December 28, 9:30 AM", for recent events. */
export function dayAndTime(iso: string): string {
  const d = new Date(iso);
  return (
    d.toLocaleDateString("en-US", { month: "long", day: "numeric" }) +
    ", " +
    d.toLocaleTimeString("en-US", { hour: "numeric", minute: "2-digit" })
  );
}

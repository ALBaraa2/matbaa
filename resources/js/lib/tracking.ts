/** An execution counts as longer than usual above this multiple of the average. */
export const SLOW_FACTOR = 1.5;

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

/** Arabic counts change form: one and two have their own words, and 3-10 take the plural. */
function countUnit(n: number, one: string, two: string, few: string, many: string) {
    if (n === 1) return one;
    if (n === 2) return two;
    return `${n} ${n <= 10 ? few : many}`;
}

const days = (n: number) => countUnit(n, 'يوم', 'يومان', 'أيام', 'يوماً');
const hours = (n: number) => countUnit(n, 'ساعة', 'ساعتان', 'ساعات', 'ساعة');
const minutes = (n: number) => countUnit(n, 'دقيقة', 'دقيقتان', 'دقائق', 'دقيقة');

/** Durations arrive from the server in milliseconds. */
export function formatDuration(ms: number) {
    if (ms < MINUTE) return 'أقل من دقيقة';
    const d = Math.floor(ms / DAY);
    const h = Math.floor((ms % DAY) / HOUR);
    const m = Math.floor((ms % HOUR) / MINUTE);
    const parts = d > 0 ? [days(d), h > 0 && hours(h)] : [h > 0 && hours(h), m > 0 && minutes(m)];
    return parts.filter(Boolean).join(' و');
}

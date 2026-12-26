import { locale, t } from '@/lang';

export const hhmm = (ts: string) => new Date(ts).toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' });

const daysAgo = (ts: string) =>
    Math.round(
        (new Date(new Date().toDateString()).getTime() - new Date(new Date(ts).toDateString()).getTime()) / 864e5,
    );

const relative = (ts: string) => [t.common.today, t.common.yesterday][daysAgo(ts)];

const longDay = (ts: string) =>
    new Date(ts).toLocaleDateString(locale, { weekday: 'long', day: 'numeric', month: 'long' });

export const dayLabel = (ts: string) => relative(ts) ?? longDay(ts);

export function shortDay(ts: string) {
    const label = relative(ts);
    if (label) return label.toLowerCase();
    const recent = Date.now() - new Date(ts).getTime() < 6 * 864e5;
    return new Date(ts)
        .toLocaleDateString(locale, recent ? { weekday: 'short' } : { day: 'numeric', month: 'short' })
        .replace(/ de |\./g, (x) => (x === '.' ? '' : ' '));
}

// English writes the names of the days with a capital, so only today and yesterday go down.
export const when = (ts: string) => `${relative(ts)?.toLowerCase() ?? longDay(ts)} ${hhmm(ts)}`;

export const hourOrDay = (ts: string) => (daysAgo(ts) === 0 ? hhmm(ts) : shortDay(ts));

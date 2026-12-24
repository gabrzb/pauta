export const hhmm = (ts: string) => new Date(ts).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
export function dayLabel(ts: string) {
    const d = new Date(ts),
        t = new Date();
    const diff = Math.round((new Date(t.toDateString()).getTime() - new Date(d.toDateString()).getTime()) / 864e5);
    if (diff === 0) return 'Hoje';
    if (diff === 1) return 'Ontem';
    return d.toLocaleDateString('pt-BR', { weekday: 'long', day: 'numeric', month: 'long' });
}
export function shortDay(ts: string) {
    const label = dayLabel(ts);
    if (label === 'Hoje' || label === 'Ontem') return label.toLowerCase();
    const recent = Date.now() - new Date(ts).getTime() < 6 * 864e5;
    return new Date(ts)
        .toLocaleDateString('pt-BR', recent ? { weekday: 'short' } : { day: 'numeric', month: 'short' })
        .replace(/ de |\./g, (x) => (x === '.' ? '' : ' '));
}
export const when = (ts: string) => `${dayLabel(ts).toLowerCase()} ${hhmm(ts)}`;
export const hourOrDay = (ts: string) => (dayLabel(ts) === 'Hoje' ? hhmm(ts) : shortDay(ts));

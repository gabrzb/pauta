import { useEffect, useRef } from 'react';
import { router } from '@inertiajs/react';

const windows: HTMLElement[] = [];
let entries = 0;
let visits = 0;
let leaving = false;
let undoing = false;
let opener = '';
let top: { state: unknown; url: string };

const remember = () => (top = { state: history.state, url: location.href });

function settle() {
    const extra = entries - windows.length;
    if (extra <= 0 || visits || undoing) return;
    remember();
    entries -= extra;
    undoing = true;
    history.go(-extra);
}

// Must register before Inertia's own popstate listener.
addEventListener('popstate', (e) => {
    if (!e.isTrusted || (!undoing && !entries)) return;
    e.stopImmediatePropagation();
    history.replaceState(top.state, '', top.url);
    if (undoing) {
        undoing = false;
        settle();
        return;
    }
    entries--;
    windows.at(-1)?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
});

router.on('before', ({ detail: { visit } }) => {
    if (!entries || visit.async || visit.prefetch || visit.replace) return;
    visit.replace = true;
    leaving = true;
});
router.on('start', ({ detail: { visit } }) => {
    if (!visit.async && !visit.prefetch) visits++;
});
router.on('finish', ({ detail: { visit } }) => {
    if (visit.async || visit.prefetch) return;
    visits--;
    if (leaving && location.href !== opener) entries = 0;
    if (entries) remember();
    setTimeout(settle);
});

export function BackCloses() {
    const inside = useRef<HTMLSpanElement>(null);
    useEffect(() => {
        const self = inside.current!;
        windows.push(self);
        if (entries < windows.length) {
            if (!entries) {
                opener = location.href;
                leaving = false;
            }
            history.pushState(history.state, '');
            entries++;
            remember();
        }
        return () => {
            windows.splice(windows.indexOf(self), 1);
            setTimeout(settle);
        };
    }, []);
    return <span ref={inside} hidden />;
}

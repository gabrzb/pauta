import { useEffect, useLayoutEffect, useRef, useState, type PointerEvent } from 'react';
import { router } from '@inertiajs/react';
import { isListPath } from '@/components/loading';
import { isPhone } from '@/lib/utils';

export const isConversation = (path: string) => /^\/w\/[^/]+\/c\/\d+$/.test(path);

const SLOP = 10;

// Must register before Inertia's own popstate listener.
let onBack: ((e: PopStateEvent) => void) | undefined;
let onCover: (() => void) | undefined;
addEventListener('popstate', (e) => {
    if (!onCover) return onBack?.(e);
    e.stopImmediatePropagation();
    onCover();
});

export function useBackToClose(onClose: () => void) {
    useEffect(() => {
        history.pushState(history.state, '');
        onCover = onClose;
        return () => (onCover = undefined);
    }, []);
    return () => history.back();
}

export function useSlide(pathname: string, list: string, covered: boolean) {
    const page = useRef<HTMLElement>(null);
    const moving = useRef<Animation>(null);
    const leaving = useRef(false);
    const pull = useRef<{ x: number; y: number; at: number; on: boolean } | null>(null);
    const [entering, setEntering] = useState<string | null>(null);
    const [open, setOpen] = useState(false);

    const slide = async (from: number, to: number) => {
        const el = page.current;
        if (!el) return;
        moving.current?.cancel();
        moving.current = el.animate([{ transform: `translateX(${from}px)` }, { transform: `translateX(${to}px)` }], {
            duration: matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : 280,
            easing: 'cubic-bezier(0.32, 0.72, 0, 1)',
            fill: 'both',
        });
        el.style.transform = '';
        await moving.current.finished;
    };
    const rest = () => {
        moving.current?.cancel();
        moving.current = null;
        leaving.current = false;
        setOpen(false);
    };
    const leave = (go: () => void, from = 0) => {
        leaving.current = true;
        setOpen(true);
        slide(from, innerWidth).then(go, () => {});
    };

    useLayoutEffect(() => {
        if (entering) slide(innerWidth, 0).then(rest, () => {});
    }, [entering]);
    useLayoutEffect(() => {
        if (isListPath(pathname)) rest();
        else setEntering(null);
    }, [pathname]);

    useEffect(() => {
        const stop = [
            router.on('before', (event) => {
                const { visit } = event.detail;
                if (visit.method !== 'get' || visit.async || visit.prefetch || visit.only.length) return;
                if (!isPhone() || covered) return;
                const to = visit.url.pathname;
                if (isListPath(pathname) && isConversation(to)) {
                    setOpen(true);
                    setEntering(to);
                } else if (leaving.current && isConversation(to)) {
                    leaving.current = false;
                    slide(page.current?.getBoundingClientRect().left ?? 0, 0).then(rest, () => {});
                } else if (isConversation(pathname) && to === list && !leaving.current) {
                    event.preventDefault();
                    leave(() => router.visit(visit.url));
                }
            }),
            router.on('finish', ({ detail: { visit } }) => {
                if (visit.async || visit.prefetch || visit.interrupted) return;
                if (isListPath(location.pathname)) setEntering(null);
                else if (leaving.current) rest();
            }),
        ];
        onBack = (e) => {
            if (!isPhone() || covered || leaving.current || e.hasUAVisualTransition) return;
            if (!isConversation(pathname) || !isListPath(location.pathname)) return;
            e.stopImmediatePropagation();
            leave(() => dispatchEvent(new PopStateEvent('popstate', { state: history.state })));
        };
        return () => (stop.forEach((off) => off()), (onBack = undefined));
    }, [pathname, list, covered]);

    const settle = (e: PointerEvent, cancelled: boolean) => {
        const p = pull.current;
        pull.current = null;
        if (!p?.on) return;
        const moved = Math.max(0, e.clientX - p.x - SLOP);
        const quick = moved > 40 && moved / (e.timeStamp - p.at) > 0.5;
        if (!cancelled && (moved > innerWidth / 3 || quick)) leave(() => router.visit(list), moved);
        else slide(moved, 0).then(rest, () => {});
    };

    return {
        entering,
        open,
        page: {
            ref: page,
            onPointerDown: (e: PointerEvent<HTMLElement>) => {
                const el = e.target as Element;
                if (e.pointerType !== 'touch' || !e.isPrimary || !isPhone() || !isConversation(pathname)) return;
                if (moving.current || !e.currentTarget.contains(el) || el.closest('textarea, input')) return;
                pull.current = { x: e.clientX, y: e.clientY, at: e.timeStamp, on: false };
            },
            onPointerMove: (e: PointerEvent<HTMLElement>) => {
                const p = pull.current;
                if (!p) return;
                const x = e.clientX - p.x;
                if (!p.on) {
                    if (Math.abs(e.clientY - p.y) > SLOP || x < -SLOP) pull.current = null;
                    if (x <= SLOP || !pull.current) return;
                    p.on = true;
                    e.currentTarget.setPointerCapture(e.pointerId);
                    setOpen(true);
                }
                e.currentTarget.style.transform = `translateX(${Math.max(0, x - SLOP)}px)`;
            },
            onPointerUp: (e: PointerEvent<HTMLElement>) => settle(e, false),
            onPointerCancel: (e: PointerEvent<HTMLElement>) => settle(e, true),
        },
    };
}

import { useLayoutEffect, useRef, type UIEvent } from 'react';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';

/** Keeps a list's distance to its end as content changes, so new messages show and older ones push nothing.
 * Hiding the list loses its place, which it takes back when it shows again. */
export function useStickToEnd(content: unknown, hidden = false) {
    const ref = useRef<HTMLDivElement>(null);
    const bottom = useRef(0);
    useLayoutEffect(() => {
        const el = ref.current;
        if (el) el.scrollTop = el.scrollHeight - el.clientHeight - bottom.current;
    }, [content, hidden]);
    const onScroll = (e: UIEvent<HTMLDivElement>) => {
        const el = e.currentTarget;
        const left = el.scrollHeight - el.clientHeight - el.scrollTop;
        bottom.current = left < 40 ? 0 : left;
    };
    return { log: { ref, onScroll }, toEnd: () => void (bottom.current = 0) };
}

export function LoadError({ error, onRetry, className }: { error: string; onRetry: () => void; className?: string }) {
    return (
        <p
            role="alert"
            className={cn('flex items-center gap-3 border-t px-4 py-2 text-sm text-destructive', className)}
        >
            <span className="flex-1">{error}</span>
            <Button variant="outline" size="sm" onClick={onRetry}>
                Tentar de novo
            </Button>
        </p>
    );
}

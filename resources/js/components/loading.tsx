import { useEffect, useState } from 'react';
import { router, usePage } from '@inertiajs/react';
import { Skeleton } from '@/components/ui/skeleton';
import { cn } from '@/lib/utils';

/** The page being loaded, once it takes long enough to notice; null again in the very render that shows it. */
export function usePendingPath() {
    const { url } = usePage();
    const [pending, setPending] = useState<{ path: string; from: string } | null>(null);
    useEffect(() => {
        let timer: ReturnType<typeof setTimeout>;
        const stop = [
            router.on('start', ({ detail: { visit } }) => {
                if (visit.async || visit.prefetch) return;
                clearTimeout(timer);
                setPending(null);
                const path = visit.url.pathname;
                if (visit.method !== 'get' || visit.only.length || path === location.pathname) return;
                timer = setTimeout(() => setPending({ path, from: url }), 150);
            }),
            router.on('finish', ({ detail: { visit } }) => {
                // An interrupted visit gave way to another, which has its own timer.
                if (visit.async || visit.prefetch || visit.interrupted) return;
                clearTimeout(timer);
                setPending(null);
            }),
        ];
        return () => (clearTimeout(timer), stop.forEach((off) => off()));
    }, [url]);
    return pending?.from === url ? pending.path : null;
}

/** The pages that, on a phone, are the sidebar's list itself. */
export const isListPath = (path: string) => /^\/w\/[^/]+(\/dms)?\/?$/.test(path);

const WIDTHS = ['w-3/5', 'w-4/5', 'w-2/5', 'w-1/2', 'w-2/3'];

/** Rows of a picture and two lines, as people, messages and mentions show. */
export function RowsSkeleton({ rows = 5, className }: { rows?: number; className?: string }) {
    return (
        <div role="status" className={cn('space-y-4 p-3', className)}>
            <span className="sr-only">Carregando…</span>
            {Array.from({ length: rows }, (_, i) => (
                <div key={i} className="flex gap-2.5">
                    <Skeleton className="size-8 shrink-0" />
                    <div className="flex-1 space-y-2 py-0.5">
                        <Skeleton className="h-3 w-28" />
                        <Skeleton className={cn('h-3', WIDTHS[i % WIDTHS.length])} />
                    </div>
                </div>
            ))}
        </div>
    );
}

function ConversationSkeleton() {
    return (
        <>
            <div className="flex h-13 shrink-0 items-center border-b px-4">
                <Skeleton className="h-4 w-36" />
            </div>
            <RowsSkeleton rows={7} className="flex min-h-0 flex-1 flex-col justify-end overflow-hidden px-4" />
            <div className="shrink-0 p-4">
                <Skeleton className="h-20 rounded-lg" />
            </div>
        </>
    );
}

function ListSkeleton() {
    return (
        <>
            <div className="flex h-13 shrink-0 items-center border-b px-4">
                <Skeleton className="h-4 w-36" />
            </div>
            <RowsSkeleton rows={8} className="p-4" />
        </>
    );
}

function FormSkeleton() {
    return (
        <div role="status" className="space-y-6 p-4 md:max-w-2xl md:p-8">
            <span className="sr-only">Carregando…</span>
            <Skeleton className="h-6 w-44" />
            {WIDTHS.map((width) => (
                <div key={width} className="space-y-2">
                    <Skeleton className="h-3 w-24" />
                    <Skeleton className="h-9" />
                </div>
            ))}
        </div>
    );
}

function TableSkeleton() {
    return (
        <div role="status" className="space-y-6 p-4 md:p-8">
            <span className="sr-only">Carregando…</span>
            <Skeleton className="h-6 w-44" />
            <Skeleton className="h-8 max-w-sm" />
            <div className="space-y-5">
                {Array.from({ length: 8 }, (_, i) => (
                    <div key={i} className="flex gap-6">
                        <Skeleton className="h-4 flex-2" />
                        <Skeleton className="h-4 flex-1" />
                        <Skeleton className="h-4 flex-1 max-md:hidden" />
                        <Skeleton className="h-4 w-16" />
                    </div>
                ))}
            </div>
        </div>
    );
}

function shapeOf(path: string) {
    if (/^\/superadmin\/(settings|mail|security)|\/(profile|preferences)$|\/c\/\d+\/settings$/.test(path))
        return FormSkeleton;
    if (/^\/superadmin|^\/w\/[^/]+\/admin/.test(path)) return TableSkeleton;
    if (/\/c\/\d+$/.test(path) || isListPath(path)) return ConversationSkeleton;
    return path.startsWith('/w/') ? ListSkeleton : null;
}

/** Covers a layout's main area with the shape of the page on its way; the parent is `relative`. */
export function PageLoading({ path }: { path: string | null }) {
    const Shape = path && shapeOf(path);
    if (!Shape) return null;
    return (
        <div
            className={cn(
                'absolute inset-0 z-20 flex animate-in flex-col overflow-hidden bg-background duration-150 fade-in-0',
                isListPath(path) && 'max-md:hidden',
            )}
        >
            <Shape />
        </div>
    );
}

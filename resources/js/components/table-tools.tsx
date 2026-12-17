import { useEffect, useRef, useState } from 'react';
import { Link, router } from '@inertiajs/react';
import { Download, Search } from 'lucide-react';
import { Button, buttonVariants } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { cn } from '@/lib/utils';

/** A page of a list, as the server's paginator sends it. */
export interface Page<T> {
    data: T[];
    from: number | null;
    to: number | null;
    total: number;
    prev_page_url: string | null;
    next_page_url: string | null;
}

type Filters = Record<string, string | number>;

/** The filters that are set, as they go in the address. */
const set = (filters: Filters) => Object.fromEntries(Object.entries(filters).filter(([, value]) => value));

/** Returns a function that changes some of the filters in the address and goes back to the first page. */
export function useFilters<T extends Filters>(path: string, filters: T) {
    return (change: Partial<T>) =>
        router.get(path, set({ ...filters, ...change } as Filters), {
            preserveState: true,
            preserveScroll: true,
            replace: true,
        });
}

const control =
    'h-8 max-w-full rounded-md border bg-card px-2 outline-none focus-visible:ring-2 focus-visible:ring-ring';

/** A search box that filters once the person stops typing. */
export function SearchFilter({
    label,
    value,
    onChange,
}: {
    label: string;
    value: string;
    onChange: (value: string) => void;
}) {
    const [text, setText] = useState(value);
    const change = useRef(onChange);
    useEffect(() => {
        change.current = onChange;
    });
    useEffect(() => {
        if (text.trim() === value) return;
        const timer = setTimeout(() => change.current(text.trim()), 300);
        return () => clearTimeout(timer);
    }, [text, value]);

    return (
        <div className="relative w-full max-w-sm">
            <Search className="absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input
                aria-label={label}
                placeholder={label}
                className="pl-8"
                maxLength={200}
                value={text}
                onChange={(e) => setText(e.target.value)}
            />
        </div>
    );
}

export function SelectFilter({
    label,
    all,
    options,
    value,
    onChange,
}: {
    label: string;
    /** The choice that doesn't filter. */
    all: string;
    options: { value: string; label: string }[];
    value: string;
    onChange: (value: string) => void;
}) {
    return (
        <select aria-label={label} value={value} onChange={(e) => onChange(e.target.value)} className={control}>
            <option value="">{all}</option>
            {options.map((o) => (
                <option key={o.value} value={o.value}>
                    {o.label}
                </option>
            ))}
        </select>
    );
}

export function DateFilter({
    label,
    value,
    onChange,
}: {
    label: string;
    value: string;
    onChange: (value: string) => void;
}) {
    return (
        <label className="flex items-center gap-1.5 text-muted-foreground">
            {label}
            <input
                type="date"
                value={value}
                onChange={(e) => onChange(e.target.value)}
                className={`${control} text-foreground`}
            />
        </label>
    );
}

/** Downloads every row the filters match, not only the page on screen. */
export function ExportButton({ path, filters }: { path: string; filters: Filters }) {
    const query = new URLSearchParams(set(filters) as Record<string, string>).toString();
    return (
        <a
            href={query ? `${path}?${query}` : path}
            download
            className={cn(buttonVariants({ variant: 'outline' }), 'md:ml-auto')}
        >
            <Download />
            Exportar CSV
        </a>
    );
}

export function Pager({ page }: { page: Page<unknown> }) {
    if (page.total === 0) return null;
    const step = (label: string, url: string | null) =>
        url ? (
            <Link href={url} className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                {label}
            </Link>
        ) : (
            <Button variant="outline" size="sm" disabled>
                {label}
            </Button>
        );
    return (
        <nav aria-label="Páginas" className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-xs text-muted-foreground">
                {page.from ? `${page.from} a ${page.to} de ${page.total}` : `Página vazia, de ${page.total} no total`}
            </p>
            <div className="flex gap-2">
                {step('Anterior', page.prev_page_url)}
                {step('Próxima', page.next_page_url)}
            </div>
        </nav>
    );
}

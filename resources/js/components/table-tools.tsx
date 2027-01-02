import { useEffect, useRef, useState } from 'react';
import { Link, router } from '@inertiajs/react';
import { Download } from 'lucide-react';
import { Button, buttonVariants } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import { SearchInput } from '@/components/search-input';
import { t } from '@/lang';

export interface Page<T> {
    data: T[];
    from: number | null;
    to: number | null;
    total: number;
    prev_page_url: string | null;
    next_page_url: string | null;
}

type Filters = Record<string, string | number>;

const set = (filters: Filters) => Object.fromEntries(Object.entries(filters).filter(([, value]) => value));

export function useFilters<T extends Filters>(path: string, filters: T) {
    return (change: Partial<T>) =>
        router.get(path, set({ ...filters, ...change } as Filters), {
            preserveState: true,
            preserveScroll: true,
            replace: true,
        });
}

const control =
    'h-8 max-w-full max-md:min-w-0 max-md:flex-1 rounded-md border bg-card px-2 outline-none focus-visible:ring-2 focus-visible:ring-ring';

export function SearchFilter({
    label,
    placeholder,
    value,
    onChange,
}: {
    label: string;
    placeholder?: string;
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
        <SearchInput
            label={label}
            placeholder={placeholder}
            className="w-full max-w-sm max-md:max-w-none"
            maxLength={200}
            value={text}
            onChange={setText}
        />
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
        <label className="flex items-center gap-1.5 text-muted-foreground max-md:flex-1">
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

export function ExportButton({ path, filters }: { path: string; filters: Filters }) {
    const query = new URLSearchParams(set(filters) as Record<string, string>).toString();
    return (
        <a
            href={query ? `${path}?${query}` : path}
            download
            className={cn(buttonVariants({ variant: 'outline' }), 'md:ml-auto')}
        >
            <Download />
            {t.platform.exportCsv}
        </a>
    );
}

export function Pager({ page, preserveState }: { page: Page<unknown>; preserveState?: boolean }) {
    if (page.total === 0) return null;
    const step = (label: string, url: string | null) =>
        url ? (
            <Link
                href={url}
                preserveState={preserveState}
                preserveScroll={preserveState}
                className={buttonVariants({ variant: 'outline', size: 'sm' })}
            >
                {label}
            </Link>
        ) : (
            <Button variant="outline" size="sm" disabled>
                {label}
            </Button>
        );
    return (
        <nav aria-label={t.platform.pages} className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-xs text-muted-foreground">
                {page.from
                    ? t.platform.range(page.from, page.to ?? page.from, page.total)
                    : t.platform.emptyPage(page.total)}
            </p>
            <div className="flex gap-2">
                {step(t.platform.previous, page.prev_page_url)}
                {step(t.platform.next, page.next_page_url)}
            </div>
        </nav>
    );
}

import type { ReactNode } from 'react';
import { Link } from '@inertiajs/react';
import { ArrowLeft, type LucideIcon } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { t } from '@/lang';

export function EmptyState({
    icon: Icon,
    title,
    children,
    action,
}: {
    icon: LucideIcon;
    title: string;
    children: ReactNode;
    action?: ReactNode;
}) {
    return (
        <div className="flex flex-1 flex-col items-center justify-center gap-2 p-10 text-center">
            <Icon className="size-7 text-muted-foreground" aria-hidden />
            <h2 className="text-base font-bold">{title}</h2>
            <p className="max-w-xs text-muted-foreground">{children}</p>
            {action && <div className="mt-2">{action}</div>}
        </div>
    );
}

export function PageHeader({
    title,
    sub,
    back,
    children,
}: {
    title: string;
    sub?: string;
    back?: string;
    children?: ReactNode;
}) {
    return (
        <header className="flex min-h-13 items-center gap-3 border-b px-4 py-2 max-md:min-h-14 max-md:flex-wrap max-md:gap-y-1.5 max-md:py-1.5">
            {back && (
                <Button
                    variant="ghost"
                    size="icon-sm"
                    className="-mr-1 -ml-2 md:hidden"
                    aria-label={t.common.back}
                    render={<Link href={back} />}
                >
                    <ArrowLeft />
                </Button>
            )}
            <div className="min-w-0 flex-1 max-md:basis-40">
                <h1 className="truncate text-[0.95rem] font-bold">{title}</h1>
                {sub && <p className="truncate text-xs text-muted-foreground">{sub}</p>}
            </div>
            {children}
        </header>
    );
}

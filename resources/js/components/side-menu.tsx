import type { ReactNode } from 'react';
import { Link, usePage } from '@inertiajs/react';
import { ArrowLeft, type LucideIcon } from 'lucide-react';
import { cn } from '@/lib/utils';
import { useWorkspace } from '@/lib/workspace';
import { t } from '@/lang';

export interface Menu {
    label: string;
    base: string;
    items: { to: string; label: string; icon: LucideIcon }[];
    top: ReactNode;
    bottom?: ReactNode;
}

export function SideMenu({ label, base, items, top, bottom, className }: Menu & { className?: string }) {
    const { url } = usePage();
    const path = url.split('?')[0].replace(/\/$/, '');
    return (
        <nav
            aria-label={label}
            className={cn(
                'flex shrink-0 flex-wrap gap-1 border-b bg-sidebar p-2 md:w-60 md:flex-col md:flex-nowrap md:px-3 md:border-r md:border-b-0 md:py-4',
                className,
            )}
        >
            {top}
            {items.map((i) => {
                const href = base + i.to;
                const active = i.to ? path.startsWith(href) : path === href;
                return (
                    <Link
                        key={i.label}
                        href={href}
                        aria-current={active ? 'page' : undefined}
                        className={cn(
                            'relative flex h-8 shrink-0 items-center gap-2 rounded-md px-2.5 whitespace-nowrap max-md:order-1 max-md:h-10 max-md:px-2 outline-none focus-visible:ring-2 focus-visible:ring-ring',
                            active
                                ? 'bg-sidebar-accent font-semibold text-primary md:before:absolute md:before:top-1.5 md:before:left-0 md:before:h-5 md:before:w-[3px] md:before:rounded md:before:bg-primary'
                                : 'hover:bg-accent',
                        )}
                    >
                        <i.icon className="size-[15px] max-md:hidden" />
                        {i.label}
                    </Link>
                );
            })}
            {bottom}
        </nav>
    );
}

export function BackToWorkspace() {
    const { ws } = useWorkspace();
    return (
        <Link
            href={`/w/${ws}`}
            className="flex shrink-0 items-center gap-1.5 px-2.5 text-muted-foreground max-md:h-10 max-md:px-2 max-md:basis-full md:pb-3 hover:text-foreground md:flex"
        >
            <ArrowLeft className="size-3.5" />
            {t.workspace.backToWorkspace}
        </Link>
    );
}

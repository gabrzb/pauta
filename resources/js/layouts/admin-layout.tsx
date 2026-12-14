import type { ReactNode } from 'react';
import { Link } from '@inertiajs/react';
import { ArrowLeft, HardHat, ShieldCheck, Users, UsersRound } from 'lucide-react';
import { useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';

const ITEMS = [
    { to: '', label: 'Membros', icon: Users },
    { to: '/grupos', label: 'Grupos', icon: UsersRound },
    { to: '/funcionarios', label: 'Funcionários', icon: HardHat },
    { to: '/perfis', label: 'Perfis de acesso', icon: ShieldCheck },
];

export default function AdminLayout({ children }: { children: ReactNode }) {
    const { ws, url } = useWorkspace();
    const base = `/w/${ws}/admin`;
    const path = url.split('?')[0].replace(/\/$/, '');
    return (
        <div className="flex min-h-0 flex-1 flex-col md:flex-row">
            <nav
                aria-label="Administração"
                className="flex shrink-0 gap-1 overflow-x-auto border-b bg-sidebar p-2 md:w-52 md:flex-col md:overflow-visible md:border-r md:border-b-0 md:py-4"
            >
                <Link
                    href={`/w/${ws}`}
                    className="hidden items-center gap-1.5 px-2.5 pb-3 text-muted-foreground hover:text-foreground md:flex"
                >
                    <ArrowLeft className="size-3.5" />
                    Voltar ao workspace
                </Link>
                {ITEMS.map((i) => {
                    const href = base + i.to;
                    const active = i.to ? path.startsWith(href) : path === href;
                    return (
                        <Link
                            key={i.label}
                            href={href}
                            aria-current={active ? 'page' : undefined}
                            className={cn(
                                'relative flex h-8 shrink-0 items-center gap-2 rounded-md px-2.5 whitespace-nowrap outline-none focus-visible:ring-2 focus-visible:ring-ring',
                                active
                                    ? 'bg-sidebar-accent font-semibold text-primary md:before:absolute md:before:top-1.5 md:before:left-0 md:before:h-5 md:before:w-[3px] md:before:rounded md:before:bg-primary'
                                    : 'hover:bg-accent',
                            )}
                        >
                            <i.icon className="size-[15px]" />
                            {i.label}
                        </Link>
                    );
                })}
            </nav>
            <div className="flex min-h-0 flex-1 flex-col overflow-y-auto">{children}</div>
        </div>
    );
}

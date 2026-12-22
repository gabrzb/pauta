import type { ReactNode } from 'react';
import { router } from '@inertiajs/react';
import { Building2, History, LogOut, Mail, Settings, ShieldCheck } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { MenuLayout } from '@/layouts/admin-layout';
import { Logo } from '@/layouts/auth-layout';

const ITEMS = [
    { to: '', label: 'Workspaces', icon: Building2 },
    { to: '/settings', label: 'Geral', icon: Settings },
    { to: '/mail', label: 'E-mail', icon: Mail },
    { to: '/history', label: 'Histórico', icon: History },
    { to: '/security', label: 'Segurança', icon: ShieldCheck },
];

export default function SuperadminLayout({ children }: { children: ReactNode }) {
    return (
        <MenuLayout
            label="Superadmin"
            base="/superadmin"
            items={ITEMS}
            top={<Logo className="px-2.5 max-md:basis-full max-md:py-1 md:pb-4" />}
            bottom={
                <Button
                    variant="ghost"
                    className="justify-start px-2.5 text-muted-foreground max-md:ml-auto md:mt-auto"
                    onClick={() => router.post('/logout')}
                >
                    <LogOut />
                    Sair
                </Button>
            }
        >
            {children}
        </MenuLayout>
    );
}

/** A group of fields of a settings page: what it is about on the left, the fields on the right. */
export function Section({ title, desc, children }: { title: string; desc?: string; children: ReactNode }) {
    return (
        <section className="grid gap-4 border-t py-6 md:grid-cols-[240px_minmax(0,28rem)] md:gap-10">
            <div className="space-y-1">
                <h2 className="font-semibold">{title}</h2>
                {desc && <p className="text-xs leading-relaxed text-muted-foreground">{desc}</p>}
            </div>
            <div className="space-y-4">{children}</div>
        </section>
    );
}

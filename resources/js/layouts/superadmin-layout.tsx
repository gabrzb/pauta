import type { ReactNode } from 'react';
import { Building2, History, LogOut, Mail, Settings, ShieldCheck } from 'lucide-react';
import { router } from '@inertiajs/react';
import { Logo } from '@/components/logo';
import { Button } from '@/components/ui/button';
import { MenuLayout } from '@/layouts/admin-layout';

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
            top={
                <Logo className="[&>svg]:w-23 px-2.5 max-md:px-2 max-md:grow max-md:basis-[calc(100%-7rem)] md:pb-4" />
            }
            bottom={
                <Button
                    variant="ghost"
                    className="justify-start px-2.5 text-muted-foreground md:mt-auto"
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

import type { ReactNode } from 'react';
import { HardHat, ShieldCheck, Users, UsersRound } from 'lucide-react';
import { Logo } from '@/components/logo';
import { PageLoading, usePendingPath } from '@/components/loading';
import { BackToWorkspace, type Menu, SideMenu } from '@/components/side-menu';
import { useWorkspace } from '@/lib/workspace';
import { t } from '@/lang';

const ITEMS = [
    { to: '', label: t.common.members, icon: Users },
    { to: '/groups', label: t.common.groups, icon: UsersRound },
    { to: '/employees', label: t.common.employees, icon: HardHat },
    { to: '/roles', label: t.common.accessProfiles, icon: ShieldCheck },
];

export function MenuLayout({ children, ...menu }: Menu & { children: ReactNode }) {
    return (
        <div className="flex h-dvh flex-col md:flex-row">
            <SideMenu {...menu} />
            <main id="content" className="relative flex min-h-0 min-w-0 flex-1 flex-col">
                <div className="flex min-h-0 flex-1 flex-col overflow-y-auto">{children}</div>
                <PageLoading path={usePendingPath()} />
            </main>
        </div>
    );
}

export default function AdminLayout({ children }: { children: ReactNode }) {
    const { ws } = useWorkspace();
    return (
        <MenuLayout
            label={t.common.administration}
            base={`/w/${ws}/admin`}
            items={ITEMS}
            top={
                <>
                    <Logo className="px-2.5 pb-3 max-md:hidden [&>svg]:w-23" />
                    <BackToWorkspace />
                </>
            }
        >
            {children}
        </MenuLayout>
    );
}

import { Link, usePage } from '@inertiajs/react';
import { Bell, House, MessageCircle, MessagesSquare, Search, User as UserIcon } from 'lucide-react';
import { useWorkspace, isCurrent } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import type { WorkspaceProps } from '@/types';
import { t } from '@/lang';

import { CornerBadge } from '@/components/unread-badge';
import { PERSONAL, SETTINGS } from '@/lib/menus';
export function BottomNav({ onSearch }: { onSearch: () => void }) {
    const s = useWorkspace();
    const ws = s.ws;
    const mentions = usePage<WorkspaceProps>().props.newMentions ?? 0;
    const dmUnread = s.unreadDms;
    const tabs = [
        {
            to: `/w/${ws}`,
            icon: s.isRestricted ? MessagesSquare : House,
            label: s.isRestricted ? t.workspace.conversations : t.workspace.home,
            end: true,
        },
        ...(s.isRestricted ? [] : [{ to: `/w/${ws}/dms`, icon: MessageCircle, label: 'DMs', count: dmUnread }]),
        { to: `/w/${ws}/activity`, icon: Bell, label: t.common.activity, count: mentions },
    ];
    const open = s.convs.find((c) => c.id === s.openId);
    const current = (t: (typeof tabs)[number]) =>
        isCurrent(s.url, t.to, t.end) ||
        (!!open && (open.kind === 'channel' || s.isRestricted ? t.end : t.label === 'DMs'));
    const you = [...PERSONAL, ...SETTINGS].some((i) => isCurrent(s.url, `/w/${ws}${i.to}`));
    const cls =
        'relative flex flex-1 flex-col items-center gap-0.5 pt-1.5 text-[11px] outline-none focus-visible:ring-2 focus-visible:ring-ring';
    return (
        <nav
            aria-label={t.workspace.mainNavigation}
            className="flex shrink-0 border-t bg-sidebar pb-[max(env(safe-area-inset-bottom),10px)] md:hidden [@media(max-height:40rem)]:group-has-[textarea:focus]/shell:hidden"
        >
            {tabs.map((t) => (
                <Link
                    key={t.label}
                    href={t.to}
                    aria-current={current(t) ? 'page' : undefined}
                    className={cn(cls, current(t) ? 'font-semibold text-primary' : 'text-muted-foreground')}
                >
                    <t.icon className="size-5" />
                    {t.label}
                    {!!t.count && <CornerBadge className="top-0 right-auto left-1/2 ml-1.5">{t.count}</CornerBadge>}
                </Link>
            ))}
            <button onClick={onSearch} className={cn(cls, 'text-muted-foreground')}>
                <Search className="size-5" />
                {t.common.search}
            </button>
            <Link
                href={`/w/${ws}/profile`}
                aria-current={you ? 'page' : undefined}
                className={cn(cls, you ? 'font-semibold text-primary' : 'text-muted-foreground')}
            >
                <UserIcon className="size-5" />
                {t.common.you}
            </Link>
        </nav>
    );
}

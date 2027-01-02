import { type ReactNode } from 'react';
import { Link, router, usePage } from '@inertiajs/react';
import { motion } from 'motion/react';
import {
    Bell,
    ChevronDown,
    Hash,
    Lock,
    Plus,
    Search,
    ShieldUser,
    MessageSquareLock,
    SquarePen,
    Compass,
    ArrowLeftRight,
} from 'lucide-react';
import { useWorkspace, isCurrent } from '@/lib/workspace';
import { cn, fast } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
    DropdownMenuGroup,
    DropdownMenuLabel,
} from '@/components/ui/dropdown-menu';
import { Avatar, PresenceDot } from '@/components/avatar';
import { CreateChannel } from '@/components/channels';
import { NewMessage } from '@/components/people-picker';
import { t } from '@/lang';

import { UnreadBadge } from '@/components/unread-badge';
import { PERSONAL } from '@/lib/menus';
function Item({
    to,
    icon: Icon,
    label,
    count,
    bold,
    dot,
    avatar,
    sub,
}: {
    to: string;
    icon?: typeof Hash;
    label: string;
    count?: number;
    bold?: boolean;
    dot?: ReactNode;
    avatar?: ReactNode;
    sub?: string;
}) {
    const isActive = isCurrent(usePage().url, to);
    return (
        <Link
            href={to}
            aria-current={isActive ? 'page' : undefined}
            className={cn(
                'relative flex h-[30px] items-center gap-2.5 rounded-md px-2.5 outline-none focus-visible:ring-2 focus-visible:ring-ring max-md:h-11 max-md:text-base',
                avatar && 'max-md:h-13',
                isActive
                    ? 'bg-sidebar-accent font-semibold text-primary'
                    : bold || count
                      ? 'font-semibold text-foreground hover:bg-accent'
                      : 'text-muted-foreground hover:bg-accent hover:text-foreground',
            )}
        >
            {isActive && (
                <motion.span
                    layoutId="side-ind"
                    transition={fast}
                    className="absolute top-1.5 left-0 h-[18px] w-[3px] rounded bg-primary"
                />
            )}
            {avatar && <span className="md:hidden">{avatar}</span>}
            <span className={cn('contents', avatar && 'max-md:hidden')}>
                {dot ?? (Icon && <Icon className="size-[15px] shrink-0 max-md:size-5" aria-hidden />)}
            </span>
            <span className="min-w-0 flex-1 truncate">
                {label}
                {sub && (
                    <span className="block truncate text-sm font-normal text-muted-foreground md:hidden">{sub}</span>
                )}
            </span>
            {!!count && <UnreadBadge aria-label={t.common.unread(count)}>{count}</UnreadBadge>}
        </Link>
    );
}

export function PersonalLinks() {
    const s = useWorkspace();
    const base = `/w/${s.ws}`;
    return (
        <>
            {PERSONAL.map((i) => (
                <Item
                    key={i.to}
                    to={base + i.to}
                    icon={i.icon}
                    label={i.label}
                    bold={i.to === '/drafts' && Object.keys(s.drafts).length > 0}
                />
            ))}
        </>
    );
}

export function SidebarContent({ onSearch }: { onSearch: () => void }) {
    const s = useWorkspace();
    const w = s.workspace;
    const base = `/w/${s.ws}`;
    const channels = s.convs.filter((c) => c.kind === 'channel');
    const dms = s.convs.filter((c) => c.kind !== 'channel');
    const name = (
        <>
            <span
                aria-hidden
                className="mr-1 flex size-8 items-center justify-center rounded-lg bg-primary text-xs text-primary-foreground md:hidden"
            >
                {w.initials}
            </span>
            {w.name}
        </>
    );
    return (
        <>
            <div className="flex h-13 shrink-0 items-center justify-between border-b border-sidebar-border px-3.5 max-md:h-14 max-md:pr-4 max-md:pl-3">
                {!s.isRestricted && (
                    <DropdownMenu>
                        <DropdownMenuTrigger
                            render={
                                <button className="flex items-center gap-1.5 rounded-md px-1 text-[0.95rem] font-bold outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring max-md:h-11 md:hidden" />
                            }
                        >
                            {name}
                            <ChevronDown className="size-3.5 text-muted-foreground" />
                        </DropdownMenuTrigger>
                        <DropdownMenuContent className="w-60">
                            <DropdownMenuGroup>
                                <DropdownMenuLabel>{w.domain}</DropdownMenuLabel>
                            </DropdownMenuGroup>
                            <DropdownMenuGroup>
                                <DropdownMenuLabel>{t.workspace.switch}</DropdownMenuLabel>
                                {s.workspaces
                                    .filter((x) => x.id !== w.id)
                                    .map((x) => (
                                        <DropdownMenuItem key={x.id} onClick={() => router.visit(`/w/${x.id}`)}>
                                            <ArrowLeftRight />
                                            {x.name}
                                        </DropdownMenuItem>
                                    ))}
                                <DropdownMenuItem onClick={() => router.visit('/join')}>
                                    <Plus />
                                    {t.workspace.joinAnother}
                                </DropdownMenuItem>
                            </DropdownMenuGroup>
                        </DropdownMenuContent>
                    </DropdownMenu>
                )}
                <p
                    className={cn(
                        'min-w-0 truncate px-1 text-[0.95rem] font-bold',
                        s.isRestricted ? 'flex items-center gap-1.5' : 'max-md:hidden',
                    )}
                >
                    {name}
                </p>
                <div className="flex shrink-0 gap-1.5">
                    {s.isAdmin && (
                        <Button
                            size="icon-sm"
                            aria-label={t.common.administration}
                            title={t.common.administration}
                            render={<Link href={`${base}/admin`} />}
                        >
                            <ShieldUser />
                        </Button>
                    )}
                    <NewMessage
                        trigger={
                            <Button
                                variant="outline"
                                size="icon-sm"
                                aria-label={t.common.newMessage}
                                title={t.common.newMessage}
                            />
                        }
                    >
                        <SquarePen />
                    </NewMessage>
                </div>
            </div>
            <nav
                aria-label={t.workspace.navigation}
                className="flex min-h-0 flex-1 flex-col gap-px overflow-y-auto px-2 py-2.5 max-md:px-1.5"
            >
                <button
                    onClick={onSearch}
                    className="mb-2 flex h-8 max-md:hidden items-center gap-2 rounded-md border bg-card px-2.5 text-muted-foreground outline-none hover:border-muted-foreground focus-visible:ring-2 focus-visible:ring-ring"
                >
                    <Search className="size-3.5" />
                    <span className="flex-1 text-left">
                        {s.isRestricted ? t.common.search : t.workspace.searchIn(w.name.split(' ')[0])}
                    </span>
                    <span className="flex gap-0.5 font-mono text-[10px] font-semibold">
                        <kbd className="rounded border px-1">Ctrl</kbd>
                        <kbd className="rounded border px-1">K</kbd>
                    </span>
                </button>
                <div className="contents max-md:hidden">
                    <PersonalLinks />
                </div>
                <Section
                    title={t.common.channels}
                    action={
                        s.can('create_channels') && (
                            <CreateChannel
                                trigger={
                                    <button
                                        aria-label={t.common.createChannel}
                                        className="rounded p-0.5 hover:bg-accent hover:text-foreground max-md:-my-3 max-md:-mr-3 max-md:p-3"
                                    />
                                }
                            >
                                <Plus className="size-3.5 max-md:size-5" />
                            </CreateChannel>
                        )
                    }
                />
                {s.can('browse_channels') && (
                    <Item to={`${base}/channels`} icon={Compass} label={t.workspace.explore} />
                )}
                {!channels.length && (
                    <p className="px-2.5 py-1.5 text-muted-foreground">
                        {s.can('browse_channels') ? t.workspace.noChannels : t.workspace.noChannelsAsk}
                    </p>
                )}
                {channels.map((c) => (
                    <Item
                        key={c.id}
                        to={`${base}/c/${c.id}`}
                        icon={c.private ? Lock : Hash}
                        label={c.name}
                        count={c.muted ? 0 : s.unread(c.id)}
                    />
                ))}
                <Section
                    title={t.common.directMessages}
                    action={
                        <NewMessage
                            trigger={
                                <button
                                    aria-label={t.workspace.newDm}
                                    className="rounded p-0.5 hover:bg-accent hover:text-foreground max-md:-my-3 max-md:-mr-3 max-md:p-3"
                                />
                            }
                        >
                            <Plus className="size-3.5 max-md:size-5" />
                        </NewMessage>
                    }
                />
                {dms.map((c) => {
                    const others = c.members.filter((m) => m !== s.me.id).map(s.user);
                    return (
                        <Item
                            key={c.id}
                            to={`${base}/c/${c.id}`}
                            label={c.kind === 'group' ? others.map((u) => u.name.split(' ')[0]).join(', ') : c.name}
                            count={s.unread(c.id)}
                            sub={c.last}
                            avatar={<Avatar user={others[0]} size={36} />}
                            dot={
                                <PresenceDot
                                    presence={
                                        others.some((u) => u.presence === 'online') ? 'online' : others[0]?.presence
                                    }
                                />
                            }
                        />
                    );
                })}
            </nav>
            <div className="flex h-13 shrink-0 items-center gap-2.5 border-t border-sidebar-border px-3 max-md:hidden">
                <Link
                    href={`${base}/profile`}
                    className="flex min-w-0 flex-1 items-center gap-2.5 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                    <span className="relative">
                        <Avatar user={s.me} size={30} />
                        <PresenceDot
                            presence={s.me.presence}
                            className="absolute -right-0.5 -bottom-0.5 ring-2 ring-sidebar"
                        />
                    </span>
                    <span className="min-w-0">
                        <span className="block truncate font-semibold">{s.me.name}</span>
                        <span className="block truncate text-[11px] text-muted-foreground">
                            {s.isRestricted ? (
                                <span className="inline-flex items-center gap-1">
                                    <MessageSquareLock className="size-3" />
                                    {t.workspace.messagesOnly}
                                </span>
                            ) : (
                                <>
                                    {s.me.presence === 'online' ? t.workspace.active : t.workspace.away}
                                    {s.me.status ? ` · ${s.me.status}` : ''}
                                </>
                            )}
                        </span>
                    </span>
                </Link>
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label={t.common.activity}
                    title={t.common.activity}
                    aria-current={isCurrent(s.url, `${base}/activity`) ? 'page' : undefined}
                    className="aria-[current=page]:text-primary"
                    render={<Link href={`${base}/activity`} />}
                >
                    <Bell />
                </Button>
            </div>
        </>
    );
}
function Section({ title, action }: { title: string; action?: ReactNode }) {
    return (
        <div className="px-2.5 pt-3.5 pb-1 text-xs text-muted-foreground">
            <div className="flex items-center justify-between font-semibold">
                <h2>{title}</h2>
                {action}
            </div>
        </div>
    );
}

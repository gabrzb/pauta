import { useEffect, useMemo, useState, type ReactNode } from 'react';
import { Link, router, usePage } from '@inertiajs/react';
import { AnimatePresence, motion } from 'motion/react';
import {
    Bell,
    Bookmark,
    ChevronDown,
    Hash,
    House,
    Lock,
    MessageCircle,
    MessagesSquare,
    Paperclip,
    PencilLine,
    Plus,
    Search,
    Settings,
    ShieldUser,
    MessageSquareLock,
    SquarePen,
    User as UserIcon,
    Users,
    WifiOff,
    X,
    Compass,
    LogOut,
    ArrowLeftRight,
} from 'lucide-react';
import { WorkspaceActionsContext, lastWorkspace, serverActions, usePanel, useWorkspace } from '@/lib/workspace';
import { PageLoading, usePendingPath } from '@/components/loading';
import { useSlide } from '@/lib/slide';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
    DropdownMenuGroup,
    DropdownMenuLabel,
} from '@/components/ui/dropdown-menu';
import { Avatar, PresenceDot } from '@/components/avatar';
import { BackToWorkspace, SideMenu } from '@/components/side-menu';
import { isListPath } from '@/lib/slide';
import { fast } from '@/lib/utils';
import { CreateChannel } from '@/components/channels';
import { DmList } from '@/components/dms';
import { NewMessage } from '@/components/people-picker';
import { SearchDialog } from '@/components/search';
import { RightPanel } from '@/components/panel';
import { Realtime } from '@/components/realtime';
import { echoIsConfigured } from '@laravel/echo-react';
import type { WorkspaceProps } from '@/types';
import { t } from '@/lang';

function inDms(s: ReturnType<typeof useWorkspace>) {
    const open = s.conv(s.openId ?? '');
    return !s.isRestricted && (isCurrent(s.url, `/w/${s.ws}/dms`) || (!!open && open.kind !== 'channel'));
}

const railButton =
    'flex size-[38px] items-center justify-center rounded-lg text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring';

function RailBadge({ n }: { n: number }) {
    return (
        <span className="absolute -top-1 -right-1.5 min-w-4 rounded-full bg-primary px-1 text-center text-[10px] leading-4 font-bold text-primary-foreground">
            {n}
        </span>
    );
}

function RailMark() {
    return (
        <motion.span
            layoutId="ws-ind"
            transition={fast}
            className="absolute top-2 -left-3.5 h-5 w-[3px] rounded-r bg-foreground"
        />
    );
}

function AccountMenu() {
    const base = `/w/${useWorkspace().ws}`;
    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={
                    <button
                        aria-label={t.workspace.account}
                        title={t.workspace.account}
                        className={cn(railButton, 'mt-auto hover:bg-accent')}
                    />
                }
            >
                <Settings className="size-4" />
            </DropdownMenuTrigger>
            <DropdownMenuContent side="right" align="end" className="w-52">
                <DropdownMenuItem onClick={() => router.visit(`${base}/profile`)}>
                    <UserIcon />
                    {t.common.profile}
                </DropdownMenuItem>
                <DropdownMenuItem onClick={() => router.visit(`${base}/preferences`)}>
                    <Settings />
                    {t.common.preferences}
                </DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem onClick={() => router.post('/logout')}>
                    <LogOut />
                    {t.common.logOut}
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}

const SETTINGS = [
    { to: '/profile', label: t.common.profile, icon: UserIcon },
    { to: '/preferences', label: t.common.preferences, icon: Settings },
];

function SettingsMenu() {
    const { ws } = useWorkspace();
    return (
        <SideMenu
            className="max-md:hidden"
            label={t.workspace.settings}
            base={`/w/${ws}`}
            items={SETTINGS}
            top={<BackToWorkspace />}
            bottom={
                <Button
                    variant="ghost"
                    className="mt-auto justify-start px-2.5 text-muted-foreground"
                    onClick={() => router.post('/logout')}
                >
                    <LogOut />
                    {t.common.logOut}
                </Button>
            }
        />
    );
}

function Rail() {
    const s = useWorkspace();
    const dms = inDms(s);
    const unreadDms = s.unreadDms;
    return (
        <nav
            aria-label={t.workspace.workspaces}
            className="hidden w-16 shrink-0 flex-col items-center gap-2.5 bg-rail py-3 md:flex"
        >
            {!s.isRestricted && (
                <>
                    <Tooltip>
                        <TooltipTrigger
                            render={
                                <Link
                                    href={`/w/${s.ws}/dms`}
                                    aria-current={dms ? 'page' : undefined}
                                    aria-label={unreadDms ? t.workspace.unreadDms(unreadDms) : t.common.directMessages}
                                    className={cn(
                                        railButton,
                                        'relative border',
                                        dms
                                            ? 'border-transparent bg-foreground text-background hover:text-background'
                                            : 'bg-card text-foreground',
                                    )}
                                />
                            }
                        >
                            {dms && <RailMark />}
                            <MessagesSquare className="size-4" />
                            {unreadDms > 0 && <RailBadge n={unreadDms} />}
                        </TooltipTrigger>
                        <TooltipContent side="right">{t.common.directMessages}</TooltipContent>
                    </Tooltip>
                    <span aria-hidden className="h-0.5 w-[22px] rounded-full bg-muted-foreground/45" />
                </>
            )}
            {s.workspaces
                .filter((w) => !s.isRestricted || w.id === s.ws)
                .map((w) => {
                    const on = w.id === s.ws && !dms;
                    return (
                        <Tooltip key={w.id}>
                            <TooltipTrigger
                                render={
                                    <button
                                        onClick={() => router.visit(`/w/${w.id}`)}
                                        aria-current={on ? 'page' : undefined}
                                        aria-label={w.unread && !on ? t.workspace.unreadIn(w.name, w.unread) : w.name}
                                        className="relative outline-none focus-visible:[&>span]:ring-2 focus-visible:[&>span]:ring-ring"
                                    />
                                }
                            >
                                {on && <RailMark />}
                                <span
                                    className={cn(
                                        'flex size-[38px] items-center justify-center rounded-lg border text-[0.8rem] font-bold transition-colors',
                                        on
                                            ? 'border-transparent bg-primary text-primary-foreground'
                                            : 'bg-card text-muted-foreground hover:text-foreground',
                                    )}
                                >
                                    {w.initials}
                                </span>
                                {w.unread > 0 && !on && <RailBadge n={w.unread} />}
                            </TooltipTrigger>
                            <TooltipContent side="right">{w.name}</TooltipContent>
                        </Tooltip>
                    );
                })}
            {!s.isRestricted && (
                <Tooltip>
                    <TooltipTrigger
                        render={
                            <Link
                                href="/join"
                                aria-label={t.workspace.joinAnother}
                                className={cn(railButton, 'border border-dashed hover:bg-accent')}
                            />
                        }
                    >
                        <Plus className="size-4" />
                    </TooltipTrigger>
                    <TooltipContent side="right">{t.workspace.joinAnother}</TooltipContent>
                </Tooltip>
            )}
            <AccountMenu />
        </nav>
    );
}

function isCurrent(url: string, to: string, end = false) {
    const path = url.split('?')[0];
    return path === to || (!end && path.startsWith(`${to}/`));
}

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
            {!!count && (
                <span
                    className="min-w-[18px] rounded-full bg-primary px-1.5 text-center text-[11px] leading-[18px] font-bold text-primary-foreground"
                    aria-label={t.common.unread(count)}
                >
                    {count}
                </span>
            )}
        </Link>
    );
}

export function PersonalLinks() {
    const s = useWorkspace();
    const base = `/w/${s.ws}`;
    return (
        <>
            <Item to={`${base}/threads`} icon={MessagesSquare} label={t.chat.threads} />
            <Item
                to={`${base}/drafts`}
                icon={PencilLine}
                label={t.common.drafts}
                bold={Object.keys(s.drafts).length > 0}
            />
            <Item to={`${base}/saved`} icon={Bookmark} label={t.common.savedItems} />
            <Item to={`${base}/files`} icon={Paperclip} label={t.common.files} />
            <Item to={`${base}/people`} icon={Users} label={t.common.people} />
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

function BottomNav({ onSearch }: { onSearch: () => void }) {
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
    const you = ['profile', 'threads', 'drafts', 'saved', 'files', 'people', 'preferences'].some((p) =>
        isCurrent(s.url, `/w/${ws}/${p}`),
    );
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
                    {!!t.count && (
                        <span className="absolute top-0 left-1/2 ml-1.5 min-w-4 rounded-full bg-primary px-1 text-center text-[10px] leading-4 font-bold text-primary-foreground">
                            {t.count}
                        </span>
                    )}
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

function useOnline() {
    const [online, setOnline] = useState(navigator.onLine);
    useEffect(() => {
        const up = () => setOnline(true);
        const down = () => setOnline(false);
        addEventListener('online', up);
        addEventListener('offline', down);
        return () => (removeEventListener('online', up), removeEventListener('offline', down));
    }, []);
    return online;
}

export function OfflineBanner() {
    const online = useOnline();
    const { messages } = useWorkspace();
    const queued = messages.filter((m) => m.status === 'queued').length;
    return (
        <AnimatePresence>
            {!online && (
                <motion.div
                    role="status"
                    initial={{ height: 0 }}
                    animate={{ height: 'auto' }}
                    exit={{ height: 0 }}
                    transition={fast}
                    className="overflow-hidden bg-foreground text-background"
                >
                    <p className="flex items-center gap-2 px-4 py-1.5 text-xs">
                        <WifiOff className="size-3.5" /> {t.workspace.offline}
                        {queued > 0 && <strong className="ml-auto">{t.workspace.queued(queued)}</strong>}
                    </p>
                </motion.div>
            )}
        </AnimatePresence>
    );
}

export default function Shell({ children }: { children: ReactNode }) {
    const [search, setSearch] = useState(false);
    const [panel, setPanel] = usePanel();
    const s = useWorkspace();
    const ws = s.ws;
    const pathname = s.url.split('?')[0];
    const dms = inDms(s);
    const settings = SETTINGS.some((i) => isCurrent(s.url, `/w/${ws}${i.to}`));
    const pending = usePendingPath();
    const slide = useSlide(pathname, `/w/${ws}${dms ? '/dms' : ''}`, !!panel);
    const home = isListPath(pathname) && !slide.entering && (!pending || isListPath(pending));

    useEffect(() => {
        const onKey = (e: KeyboardEvent) => {
            if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
                e.preventDefault();
                setSearch((v) => !v);
            }
            if (e.key === 'Escape' && panel && !document.querySelector('[role=dialog]')) setPanel(null);
            if (e.altKey && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
                e.preventDefault();
                const ids = s.convs.map((c) => c.id);
                const cur = ids.indexOf(pathname.split('/c/')[1]?.split('/')[0]);
                const next = e.key === 'ArrowDown' ? ids[(cur + 1) % ids.length] : ids.at(Math.max(cur, 0) - 1);
                if (next) router.visit(`/w/${ws}/c/${next}`);
            }
        };
        addEventListener('keydown', onKey);
        return () => removeEventListener('keydown', onKey);
    }, [panel, setPanel, s.convs, pathname, ws]);

    const { name, initials } = s.workspace;
    useEffect(() => lastWorkspace.set({ name, initials }), [name, initials]);

    const actions = useMemo(() => serverActions(ws, s.me.id, s.messages, s.saved), [ws, s.me.id, s.messages, s.saved]);

    return (
        <WorkspaceActionsContext.Provider value={actions}>
            <div className="group/shell flex h-dvh flex-col">
                <a
                    href="#content"
                    className="sr-only focus:not-sr-only focus:absolute focus:z-50 focus:m-2 focus:rounded focus:bg-primary focus:px-3 focus:py-1.5 focus:text-primary-foreground"
                >
                    {t.workspace.skip}
                </a>
                {ws && echoIsConfigured() && <Realtime />}
                <OfflineBanner />
                <div className="relative flex min-h-0 flex-1 max-md:overflow-hidden">
                    {settings ? (
                        <SettingsMenu />
                    ) : (
                        <>
                            <Rail />
                            <aside
                                className={cn(
                                    'w-full shrink-0 flex-col border-sidebar-border bg-sidebar md:flex md:w-66 md:border-r',
                                    home || slide.open ? 'flex' : 'hidden',
                                )}
                            >
                                {dms ? <DmList /> : <SidebarContent onSearch={() => setSearch(true)} />}
                            </aside>
                        </>
                    )}
                    <main
                        id="content"
                        {...slide.page}
                        className={cn(
                            'min-w-0 flex-1 touch-pan-y flex-col bg-background max-md:absolute max-md:inset-0 max-md:z-20 md:relative',
                            panel ? 'hidden lg:flex' : home ? 'hidden md:flex' : 'flex',
                            slide.open && 'max-md:shadow-xl',
                        )}
                    >
                        {children}
                        <PageLoading path={pending ?? slide.entering} />
                    </main>
                    <AnimatePresence mode="wait">
                        {panel && (
                            <motion.aside
                                key={panel.split(':')[0]}
                                initial={{ opacity: 0, x: 16 }}
                                animate={{ opacity: 1, x: 0 }}
                                exit={{ opacity: 0, x: 16 }}
                                transition={fast}
                                aria-label={t.workspace.sidePanel}
                                className={cn(
                                    'flex w-full shrink-0 flex-col bg-background md:w-auto md:min-w-0 md:flex-1 lg:flex-none lg:border-l',
                                    dms ? 'lg:w-75' : 'lg:w-80 xl:w-96',
                                )}
                            >
                                <RightPanel spec={panel} onClose={() => setPanel(null)} />
                            </motion.aside>
                        )}
                    </AnimatePresence>
                </div>
                <BottomNav onSearch={() => setSearch(true)} />
                <SearchDialog open={search} onOpenChange={setSearch} />
            </div>
        </WorkspaceActionsContext.Provider>
    );
}

export function CloseButton({ onClick, label = t.workspace.closePanel }: { onClick: () => void; label?: string }) {
    return (
        <Button variant="ghost" size="icon-sm" aria-label={label} onClick={onClick}>
            <X />
        </Button>
    );
}

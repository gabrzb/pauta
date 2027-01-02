import { Link, router } from '@inertiajs/react';
import { motion } from 'motion/react';
import { MessagesSquare, Plus, Settings, User as UserIcon, LogOut } from 'lucide-react';
import { useWorkspace, inDms } from '@/lib/workspace';
import { cn, fast } from '@/lib/utils';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { t } from '@/lang';

import { CornerBadge } from '@/components/unread-badge';
const railButton =
    'flex size-[38px] items-center justify-center rounded-lg text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring';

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

export function Rail() {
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
                            {unreadDms > 0 && <CornerBadge>{unreadDms}</CornerBadge>}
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
                                {w.unread > 0 && !on && <CornerBadge>{w.unread}</CornerBadge>}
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

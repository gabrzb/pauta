import { useEffect, useState } from 'react';
import { Popover } from '@base-ui/react/popover';
import { Link, router, usePage } from '@inertiajs/react';
import { Inbox } from 'lucide-react';
import { Avatar, plain, when } from '@/components/chat';
import { RowsSkeleton } from '@/components/loading';
import { Monogram } from '@/components/monogram';
import { Button } from '@/components/ui/button';
import { messagePath, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import type { Note, WorkspaceProps } from '@/types';

/** Marks read every mention up to the newest one listed: one that arrives meanwhile stays new. */
export const readMentions = (ws: string, notes: Note[]) =>
    router.post(
        `/w/${ws}/mentions/read`,
        { until: Number(notes[0].id) },
        { preserveScroll: true, preserveState: true, only: ['mentions', 'newMentions', 'items'] },
    );

/** A mention, or a reply to a thread of mine, from any workspace, linking to its message. */
export function NoteRow({ n, onOpen }: { n: Note; onOpen?: () => void }) {
    const { workspaces } = useWorkspace();
    const place = n.where || 'mensagem direta';
    return (
        <Link
            href={messagePath(n.workspace, n)}
            onClick={onOpen}
            className={cn(
                'flex gap-2.5 rounded-lg p-2.5 outline-none focus-visible:ring-2 focus-visible:ring-ring',
                n.new ? 'bg-mention' : 'text-muted-foreground hover:bg-accent/60',
            )}
        >
            <Avatar user={n.author} ws={n.workspace} size={32} />
            <span className="min-w-0 flex-1">
                <span className="flex items-center gap-1.5">
                    <span className="truncate text-[13px] font-bold text-foreground">{n.author.name}</span>
                    <Monogram ws={n.workspace} size={16} />
                    <span className="sr-only">{workspaces.find((w) => w.id === n.workspace)?.name}</span>
                    <span className="min-w-0 flex-1 truncate text-xs text-muted-foreground">
                        {n.kind === 'resposta' ? 'resposta em ' : n.parentId ? 'thread em ' : ''}
                        {place}
                    </span>
                    <time
                        dateTime={n.ts}
                        className={cn('shrink-0 text-[11px]', n.new && 'font-semibold text-mention-foreground')}
                    >
                        {when(n.ts).replace(/^hoje /, '')}
                    </time>
                    {n.new && <span className="sr-only">não lida</span>}
                </span>
                <span className="mt-0.5 line-clamp-2 text-[13px] leading-[19px] break-words">
                    {plain(n.text) || 'Arquivo'}
                </span>
            </span>
        </Link>
    );
}

/** The header's inbox: the latest mentions of every workspace, and how many are new. */
export function MentionsInbox() {
    const { ws } = useWorkspace();
    const { mentions, newMentions = 0 } = usePage<WorkspaceProps>().props;
    const [open, setOpen] = useState(false);
    useEffect(() => {
        if (open) router.reload({ only: ['mentions', 'newMentions'] });
    }, [open, newMentions]);
    return (
        <Popover.Root open={open} onOpenChange={setOpen}>
            <Popover.Trigger
                render={
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        className="relative aria-expanded:bg-accent max-md:hidden"
                        aria-label={newMentions ? `Menções, ${newMentions} novas` : 'Menções'}
                        title="Menções"
                    />
                }
            >
                <Inbox />
                {newMentions > 0 && (
                    <span className="absolute -top-1 -right-1 min-w-4 rounded-full bg-primary px-1 text-[9px] leading-[15px] font-bold text-primary-foreground">
                        {newMentions}
                    </span>
                )}
            </Popover.Trigger>
            <Popover.Portal>
                <Popover.Positioner align="end" sideOffset={8} collisionPadding={16} className="z-50">
                    <Popover.Popup className="flex max-h-(--available-height) w-[420px] max-w-[calc(100vw-2rem)] flex-col overflow-hidden rounded-xl border bg-popover text-popover-foreground shadow-xl outline-none">
                        <div className="flex items-center gap-2 px-4 pt-3.5 pb-2.5">
                            <Popover.Title className="text-[15px] font-bold">Menções</Popover.Title>
                            {newMentions > 0 && (
                                <span className="rounded-full bg-primary px-1.5 text-[11px] leading-[18px] font-bold text-primary-foreground">
                                    {newMentions} {newMentions === 1 ? 'nova' : 'novas'}
                                </span>
                            )}
                            {newMentions > 0 && !!mentions?.length && (
                                <button
                                    onClick={() => readMentions(ws, mentions)}
                                    className="ml-auto rounded text-xs font-semibold text-primary outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring"
                                >
                                    Marcar como lidas
                                </button>
                            )}
                        </div>
                        <ul className="min-h-0 flex-1 space-y-0.5 overflow-y-auto px-1.5 pb-1.5">
                            {mentions?.map((n) => (
                                <li key={n.id}>
                                    <NoteRow n={n} onOpen={() => setOpen(false)} />
                                </li>
                            ))}
                            {!mentions && (
                                <li>
                                    <RowsSkeleton rows={4} />
                                </li>
                            )}
                            {mentions?.length === 0 && (
                                <li className="px-2.5 py-6 text-center text-muted-foreground">
                                    Ninguém mencionou você ainda.
                                </li>
                            )}
                        </ul>
                        <Link
                            href={`/w/${ws}/activity?tipo=mencao`}
                            onClick={() => setOpen(false)}
                            className="border-t px-4 py-2.5 text-center text-[13px] font-semibold text-primary outline-none hover:bg-accent focus-visible:bg-accent"
                        >
                            Ver todas as menções
                        </Link>
                    </Popover.Popup>
                </Popover.Positioner>
            </Popover.Portal>
        </Popover.Root>
    );
}

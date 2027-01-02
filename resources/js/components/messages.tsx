import { Fragment, useEffect, useMemo, useRef, useState } from 'react';
import { Link } from '@inertiajs/react';
import { AnimatePresence, motion } from 'motion/react';
import {
    Bold,
    Bookmark,
    BookmarkCheck,
    CircleAlert,
    Clock,
    Copy,
    Hash,
    Link2,
    MessageCircle,
    MessageSquareReply,
    MoreHorizontal,
    Pencil,
    Pin,
    PinOff,
    Reply,
    SmilePlus,
    Trash2,
} from 'lucide-react';
import { AttachmentCard } from '@/components/attachments';
import { Avatar } from '@/components/avatar';
import { Composer } from '@/components/composer';
import { EmojiPicker, recent } from '@/components/emoji';
import { IconAction } from '@/components/icon-action';
import { Quote, setReplying } from '@/components/reply';
import { RichText, mentionPattern, plain } from '@/components/rich-text';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Sheet, SheetContent, SheetTitle } from '@/components/ui/sheet';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { copy } from '@/lib/clipboard';
import { dayLabel, hhmm, when } from '@/lib/dates';
import { cn, fast, isPhone } from '@/lib/utils';
import { messagePath, usePanel, useWorkspace, useWorkspaceActions } from '@/lib/workspace';
import type { Message } from '@/types';
import { t } from '@/lang';

function linkedIn(m: Message) {
    const cards: { id: string; path: string; channel: string; text: string }[] = [];
    const text = m.text.replace(/https?:\/\/\S+#m-(\d+)/g, (url, id: string) => {
        const link = url.startsWith(`${location.origin}/w/`) && m.links?.find((l) => l.id === id);
        if (!link) return url;
        // The server also redirects old links, but Inertia loses the #m- on a redirect.
        const path = url
            .slice(location.origin.length)
            .replace(/([?&])desde=/, '$1from=')
            .replace(/([?&])painel=/, '$1panel=');
        cards.push({ ...link, path });
        return '';
    });
    return { cards, text: cards.length ? text.trim() : m.text };
}

const HELD = -1;

function MessageSheet({
    m,
    inThread,
    open,
    onOpenChange,
    onEdit,
    onRemove,
}: {
    m: Message;
    inThread?: boolean;
    open: boolean;
    onOpenChange: (open: boolean) => void;
    onEdit: () => void;
    onRemove: () => void;
}) {
    const s = useWorkspace();
    const act = useWorkspaceActions()!;
    const [, setPanel] = usePanel();
    const saved = s.saved.includes(m.id);
    const mine = m.userId === s.me.id;
    const quick = useMemo(() => recent().slice(0, 5), [open]);
    const close = (run: () => void) => () => (onOpenChange(false), run());
    const copyAnd = (text: string, done: string) => close(() => copy(text, done));
    const item = (Icon: typeof Bold, label: string, run: () => void, danger = false) => (
        <button
            onClick={run}
            className={cn(
                'flex h-12 w-full items-center gap-3.5 rounded-lg px-3 text-left text-base outline-none active:bg-accent focus-visible:ring-2 focus-visible:ring-ring',
                danger && 'text-destructive',
            )}
        >
            <Icon className="size-5" />
            {label}
        </button>
    );
    const round = 'flex size-12 items-center justify-center rounded-full bg-muted text-xl active:bg-accent';
    return (
        <Sheet open={open} onOpenChange={onOpenChange}>
            <SheetContent
                side="bottom"
                showCloseButton={false}
                finalFocus={false}
                className="max-h-[85dvh] gap-1 overflow-y-auto select-none rounded-t-2xl p-3 pb-[max(env(safe-area-inset-bottom),0.75rem)]"
            >
                <SheetTitle className="sr-only">{t.chat.messageActions}</SheetTitle>
                {s.can('react') && (
                    <div className="flex justify-between px-1 pt-1 pb-2">
                        {quick.map((e) => (
                            <button
                                key={e}
                                aria-label={t.chat.reactWith(e)}
                                className={round}
                                onClick={close(() => act.react(m.id, e))}
                            >
                                {e}
                            </button>
                        ))}
                        <EmojiPicker
                            onPick={(e) => (act.react(m.id, e), onOpenChange(false))}
                            trigger={<button aria-label={t.chat.moreEmojis} className={round} />}
                        >
                            <SmilePlus className="size-5" />
                        </EmojiPicker>
                    </div>
                )}
                {!inThread &&
                    item(
                        Reply,
                        t.chat.reply,
                        close(() => setReplying(m)),
                    )}
                {!inThread &&
                    item(
                        MessageSquareReply,
                        t.chat.replyInThread,
                        close(() => setPanel(`thread:${m.id}`)),
                    )}
                {item(
                    saved ? BookmarkCheck : Bookmark,
                    saved ? t.chat.unsave : t.common.save,
                    close(() => act.toggleSave(m.id)),
                )}
                {m.text && item(Copy, t.chat.copyText, copyAnd(m.text, t.chat.textCopied))}
                {item(
                    Link2,
                    t.chat.copyLink,
                    copyAnd(`${location.origin}${messagePath(s.ws, m)}`, t.common.linkCopied),
                )}
                {s.can('pin_and_channel_mention') &&
                    item(
                        m.pinned ? PinOff : Pin,
                        m.pinned ? t.chat.unpin : t.chat.pin,
                        close(() => act.togglePin(m.id)),
                    )}
                {mine && s.can('edit_own') && item(Pencil, t.common.edit, close(onEdit))}
                {mine && s.can('edit_own') && item(Trash2, t.chat.deleteMessage, close(onRemove), true)}
                {mine && !s.can('edit_own') && (
                    <p className="px-3 py-2 text-xs text-muted-foreground">{t.chat.editOff}</p>
                )}
            </SheetContent>
        </Sheet>
    );
}

export function threadOf(root: Message, messages: Message[]) {
    const sending = messages.filter((m) => m.parentId === root.id && m.id.startsWith('local:'));
    return {
        total: (root.thread?.replies ?? 0) + sending.length,
        users: [...new Set([...(root.thread?.users ?? []), ...sending.map((m) => m.userId)])].slice(0, 3),
        last: sending.at(-1)?.ts ?? root.thread?.last ?? root.ts,
    };
}

export function MessageRow({
    m,
    compact,
    inThread,
    arriving = false,
}: {
    m: Message;
    compact?: boolean;
    inThread?: boolean;
    arriving?: boolean;
}) {
    const s = useWorkspace();
    const actions = useWorkspaceActions();
    // Nothing but the send itself works until the server knows the message.
    const local = m.id.startsWith('local:');
    const act = local ? null : actions;
    const author = s.user(m.userId);
    const [, setPanel] = usePanel();
    const [editing, setEditing] = useState(false);
    const [confirm, setConfirm] = useState(false);
    const [reacting, setReacting] = useState(false);
    const [menu, setMenu] = useState(false);
    const [sheet, setSheet] = useState(false);
    const press = useRef(0);
    const from = useRef(0);
    const { total: replies, users: repliers, last: lastReply } = threadOf(m, s.messages);
    const mine = m.userId === s.me.id;
    const me = `@${s.me.name}`;
    const mentionsMe =
        m.text.includes(me) &&
        !!m.text
            .match(
                new RegExp(
                    mentionPattern(
                        s.members,
                        s.groupHandles.map((g) => g.handle),
                    ),
                    'gu',
                ),
            )
            ?.includes(me);
    const saved = s.saved.includes(m.id);
    const linked = linkedIn(m);
    const held = () => act && !editing && isPhone();

    return (
        <motion.article
            initial={arriving && { opacity: 0, height: 0, overflow: 'hidden' }}
            animate={{ opacity: 1, height: 'auto', transitionEnd: { overflow: 'visible' } }}
            exit={{ opacity: 0, height: 0, overflow: 'hidden' }}
            transition={fast}
            tabIndex={0}
            id={`m-${m.id}`}
            aria-label={`${author.name}, ${hhmm(m.ts)}`}
            className={cn(
                !editing && !local && 'max-md:select-none max-md:[-webkit-touch-callout:none]',
                'group relative flex shrink-0 gap-2.5 px-4 outline-none hover:bg-accent/60 focus-visible:bg-accent/60 focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:ring-inset',
                compact ? 'py-0.5 comfortable:py-1.5' : 'pt-2 pb-1 comfortable:pt-3.5 comfortable:pb-2',
                mentionsMe && 'bg-mention/70 shadow-[inset_3px_0_0_var(--primary)] hover:bg-mention',
                m.pinned && !inThread && 'shadow-[inset_3px_0_0_var(--muted-foreground)]',
            )}
            onPointerDown={(e) => {
                if (e.pointerType !== 'touch' || !e.currentTarget.contains(e.target as Node) || !held()) return;
                from.current = e.clientX;
                press.current = window.setTimeout(() => {
                    press.current = HELD;
                    setSheet(true);
                }, 450);
            }}
            onPointerMove={(e) =>
                press.current !== HELD && Math.abs(e.clientX - from.current) > 8 && clearTimeout(press.current)
            }
            onPointerUp={() => press.current !== HELD && clearTimeout(press.current)}
            onPointerCancel={() => clearTimeout(press.current)}
            onTouchEnd={(e) => {
                if (press.current !== HELD || !e.currentTarget.contains(e.target as Node)) return;
                press.current = 0;
                // Lifting the finger must not click what the sheet put under it.
                e.preventDefault();
            }}
            onContextMenu={(e) => {
                if (!e.currentTarget.contains(e.target as Node) || !held()) return;
                e.preventDefault();
                setSheet(true);
            }}
            onKeyDown={(e) => {
                if (e.target !== e.currentTarget || local || e.ctrlKey || e.metaKey || e.altKey) return;
                if (e.key === 'e' && act && mine && s.can('edit_own')) {
                    e.preventDefault();
                    setEditing(true);
                }
                if (e.key === 'r' && !inThread) {
                    e.preventDefault();
                    setPanel(`thread:${m.id}`);
                }
                if (e.key === 's') act?.toggleSave(m.id);
                if (e.key === 'q' && !inThread) {
                    e.preventDefault();
                    setReplying(m);
                }
            }}
        >
            {compact ? (
                <span className="w-9 shrink-0 pt-1 text-right text-[0.7rem] text-muted-foreground opacity-0 group-hover:opacity-100">
                    {hhmm(m.ts)}
                </span>
            ) : (
                <button
                    className="h-fit rounded-md focus-visible:ring-2 focus-visible:ring-ring outline-none"
                    onClick={() => setPanel(`profile:${author.id}`)}
                    aria-label={t.chat.seeProfileOf(author.name)}
                >
                    <Avatar user={author} />
                </button>
            )}
            <div className="min-w-0 flex-1">
                {!compact && (
                    <div className="flex items-baseline gap-2">
                        <button className="font-bold hover:underline" onClick={() => setPanel(`profile:${author.id}`)}>
                            {author.name}
                        </button>
                        <time dateTime={m.ts} className="text-xs text-muted-foreground">
                            {hhmm(m.ts)}
                        </time>
                        {m.edited && <span className="text-xs text-muted-foreground">{t.chat.edited}</span>}
                        {m.pinned && (
                            <span className="flex items-center gap-1 text-xs text-muted-foreground">
                                <Pin className="size-3" />
                                {t.chat.pinned}
                            </span>
                        )}
                    </div>
                )}
                {editing ? (
                    <Composer
                        initial={m.text}
                        autoFocus
                        submitLabel={t.common.save}
                        onCancel={() => setEditing(false)}
                        onSubmit={(t) => act?.edit(m.id, t, () => setEditing(false))}
                        placeholder={t.chat.editMessage}
                    />
                ) : (
                    <>
                        {m.replyTo && <Quote q={m.replyTo} />}
                        {(linked.text || !linked.cards.length) && <RichText text={linked.text} />}
                        {linked.cards.map((l) => (
                            <Link
                                key={l.path}
                                href={l.path}
                                className="mt-1 flex w-fit max-w-full items-center gap-2 rounded-lg border bg-card px-2.5 py-2 text-[13px] text-muted-foreground outline-none hover:border-muted-foreground focus-visible:ring-2 focus-visible:ring-ring"
                            >
                                {l.channel ? (
                                    <Hash className="size-3.5 shrink-0" />
                                ) : (
                                    <MessageCircle className="size-3.5 shrink-0" />
                                )}
                                <span className="truncate">
                                    {l.channel || t.chat.directMessageCard} · “{plain(l.text) || t.common.file}”
                                </span>
                            </Link>
                        ))}
                    </>
                )}
                {m.attachments?.map((a) => (
                    <AttachmentCard key={a.id} a={a} by={m} m={m} sending={local} />
                ))}
                {m.status === 'failed' && actions && (
                    <p className="mt-1 flex items-center gap-1.5 text-xs text-destructive" role="alert">
                        <CircleAlert className="size-3.5" /> {t.chat.notSent}
                        <button
                            className="font-semibold text-primary hover:underline"
                            onClick={() => actions.retry(m.id)}
                        >
                            {t.chat.retry}
                        </button>
                        <button
                            className="font-semibold text-muted-foreground hover:underline"
                            onClick={() => actions.discard(m.id)}
                        >
                            {t.chat.discard}
                        </button>
                    </p>
                )}
                {m.status === 'queued' && (
                    <p className="mt-1 flex items-center gap-1.5 text-xs text-muted-foreground">
                        <Clock className="size-3.5" /> {t.chat.waiting}
                    </p>
                )}
                {m.reactions.length > 0 && (
                    <div className="mt-1 flex flex-wrap items-center gap-1.5">
                        {m.reactions.map((r) => {
                            const on = r.users.includes(s.me.id);
                            return (
                                <Tooltip key={r.emoji}>
                                    <TooltipTrigger
                                        render={
                                            <button
                                                aria-pressed={on}
                                                aria-label={`${r.emoji} ${r.users.length}`}
                                                onClick={() => s.can('react') && act?.react(m.id, r.emoji)}
                                                className={cn(
                                                    'flex h-6 items-center gap-1 rounded-full border px-2 text-xs max-md:h-9 max-md:px-3 max-md:text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring',
                                                    on
                                                        ? 'border-primary bg-mention font-semibold text-primary'
                                                        : 'bg-muted text-muted-foreground hover:border-muted-foreground',
                                                )}
                                            />
                                        }
                                    >
                                        <span>{r.emoji}</span>
                                        {r.users.length}
                                    </TooltipTrigger>
                                    <TooltipContent>
                                        {r.users.map((u) => s.user(u).name.split(' ')[0]).join(', ')}
                                    </TooltipContent>
                                </Tooltip>
                            );
                        })}
                        {s.can('react') && act && (
                            <EmojiPicker
                                onPick={(e) => act.react(m.id, e)}
                                trigger={
                                    <button
                                        aria-label={t.chat.addReaction}
                                        className="flex size-6 items-center justify-center rounded-full max-md:size-9 text-muted-foreground outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring"
                                    />
                                }
                            >
                                <SmilePlus className="size-4 max-md:size-5" />
                            </EmojiPicker>
                        )}
                    </div>
                )}
                {!inThread && replies > 0 && (
                    <button
                        onClick={() => setPanel(`thread:${m.id}`)}
                        className="mt-1 flex items-center gap-2 rounded-md py-0.5 pr-2 text-left max-md:min-h-9 hover:bg-card focus-visible:ring-2 focus-visible:ring-ring outline-none"
                    >
                        <span className="flex -space-x-0.5">
                            {repliers.map((u) => (
                                <Avatar key={u} user={s.user(u)} size={20} />
                            ))}
                        </span>
                        <span className="text-[0.8rem] font-semibold text-primary">{t.chat.replies(replies)}</span>
                        <span className="text-xs text-muted-foreground">{t.chat.lastReply(when(lastReply))}</span>
                    </button>
                )}
            </div>

            {!editing && act && (
                <div
                    className={cn(
                        'absolute top-1 right-4 z-20 hidden items-center rounded-lg border bg-popover p-0.5 shadow-sm md:group-focus-within:flex md:group-hover:flex',
                        // An open menu or picker is anchored here: hiding the bar would send it to the corner.
                        (menu || reacting) && 'flex',
                    )}
                >
                    {s.can('react') && (
                        <EmojiPicker
                            onPick={(e) => act.react(m.id, e)}
                            onOpenChange={setReacting}
                            trigger={
                                <Button variant="ghost" size="icon-sm" aria-label={t.chat.react} title={t.chat.react} />
                            }
                        >
                            <SmilePlus />
                        </EmojiPicker>
                    )}
                    {!inThread && (
                        <IconAction label={`${t.chat.reply} (Q)`} onClick={() => setReplying(m)}>
                            <Reply />
                        </IconAction>
                    )}
                    {!inThread && (
                        <IconAction label={`${t.chat.replyInThread} (R)`} onClick={() => setPanel(`thread:${m.id}`)}>
                            <MessageSquareReply />
                        </IconAction>
                    )}
                    <IconAction
                        label={`${saved ? t.chat.unsave : t.common.save} (S)`}
                        onClick={() => act.toggleSave(m.id)}
                    >
                        {saved ? <BookmarkCheck className="text-primary" /> : <Bookmark />}
                    </IconAction>
                    <DropdownMenu open={menu} onOpenChange={setMenu}>
                        <DropdownMenuTrigger
                            render={<Button variant="ghost" size="icon-sm" aria-label={t.chat.moreActions} />}
                        >
                            <MoreHorizontal />
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end" className="w-52">
                            {s.can('pin_and_channel_mention') && (
                                <DropdownMenuItem onClick={() => act.togglePin(m.id)}>
                                    {m.pinned ? (
                                        <>
                                            <PinOff />
                                            {t.chat.unpin}
                                        </>
                                    ) : (
                                        <>
                                            <Pin />
                                            {t.chat.pin}
                                        </>
                                    )}
                                </DropdownMenuItem>
                            )}
                            <DropdownMenuItem
                                onClick={() => copy(`${location.origin}${messagePath(s.ws, m)}`, t.common.linkCopied)}
                            >
                                <Link2 />
                                {t.chat.copyLink}
                            </DropdownMenuItem>
                            {mine && s.can('edit_own') && (
                                <>
                                    <DropdownMenuItem onClick={() => setEditing(true)}>
                                        <Pencil />
                                        {t.common.edit} <kbd className="ml-auto text-xs text-muted-foreground">E</kbd>
                                    </DropdownMenuItem>
                                    <DropdownMenuSeparator />
                                    <DropdownMenuItem variant="destructive" onClick={() => setConfirm(true)}>
                                        <Trash2 />
                                        {t.chat.deleteMessage}
                                    </DropdownMenuItem>
                                </>
                            )}
                            {mine && !s.can('edit_own') && (
                                <p className="px-2 py-1.5 text-xs text-muted-foreground">{t.chat.editOff}</p>
                            )}
                        </DropdownMenuContent>
                    </DropdownMenu>
                </div>
            )}

            {act && (
                <MessageSheet
                    m={m}
                    inThread={inThread}
                    open={sheet}
                    onOpenChange={setSheet}
                    onEdit={() => setEditing(true)}
                    onRemove={() => setConfirm(true)}
                />
            )}

            <AlertDialog open={confirm} onOpenChange={setConfirm}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>{t.chat.deleteAsk}</AlertDialogTitle>
                        <AlertDialogDescription>{t.chat.deleteDesc(replies ?? 0)}</AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>{t.common.cancel}</AlertDialogCancel>
                        <AlertDialogAction variant="destructive" onClick={() => act?.remove(m.id)}>
                            <Trash2 />
                            {t.common.delete}
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </motion.article>
    );
}

export function MessageList({ list, inThread, unread = 0 }: { list: Message[]; inThread?: boolean; unread?: number }) {
    const firstNew = unread ? list.find((m) => Number(m.id) >= unread)?.id : undefined;
    const last = useRef(Infinity);
    useEffect(() => {
        last.current = Date.parse(list.at(-1)?.ts ?? '') || 0;
    });
    return (
        <AnimatePresence initial={false}>
            {list.map((m, i) => {
                const prev = list[i - 1];
                const newDay = !prev || dayLabel(prev.ts) !== dayLabel(m.ts);
                const compact =
                    !newDay &&
                    m.id !== firstNew &&
                    prev.userId === m.userId &&
                    new Date(m.ts).getTime() - new Date(prev.ts).getTime() < 5 * 60e3 &&
                    !inThread;
                return (
                    <Fragment key={m.clientId ? `local:${m.clientId}` : m.id}>
                        {newDay && !inThread && (
                            <div
                                className="sticky top-0 z-10 flex items-center gap-3 bg-background/95 px-4 py-2"
                                role="separator"
                                aria-label={dayLabel(m.ts)}
                            >
                                <span className="h-px flex-1 bg-border" />
                                <span className="rounded-full border bg-background px-3 py-0.5 text-xs font-semibold first-letter:uppercase">
                                    {dayLabel(m.ts)}
                                </span>
                                <span className="h-px flex-1 bg-border" />
                            </div>
                        )}
                        {m.id === firstNew && (
                            <div id="new-messages" role="separator" className="flex items-center gap-3 px-4 py-1">
                                <span className="h-px flex-1 bg-primary" />
                                <span className="text-xs font-semibold text-primary">{t.chat.newMessages}</span>
                                <span className="h-px flex-1 bg-primary" />
                            </div>
                        )}
                        <MessageRow
                            m={m}
                            compact={compact}
                            inThread={inThread}
                            arriving={Date.parse(m.ts) > last.current}
                        />
                    </Fragment>
                );
            })}
        </AnimatePresence>
    );
}

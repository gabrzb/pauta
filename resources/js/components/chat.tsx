import { Fragment, useEffect, useMemo, useRef, useState, useSyncExternalStore, type ReactNode } from 'react';
import { Link, usePage } from '@inertiajs/react';
import { Dialog as DialogPrimitive } from '@base-ui/react/dialog';
import { toast } from 'sonner';
import { AnimatePresence, motion } from 'motion/react';
import {
    ArrowLeft,
    Bold,
    Bookmark,
    BookmarkCheck,
    Code,
    Download,
    FileSpreadsheet,
    FileText,
    Hash,
    Image,
    Italic,
    Link2,
    List,
    ListOrdered,
    Plus,
    Smile,
    MessageCircle,
    MessageSquareReply,
    Reply,
    Share,
    ZoomIn,
    ZoomOut,
    MoreHorizontal,
    Paperclip,
    Pencil,
    Pin,
    PinOff,
    SendHorizontal,
    SmilePlus,
    SquareCode,
    Strikethrough,
    Trash2,
    UsersRound,
    AtSign,
    CircleAlert,
    Clock,
    Copy,
    X,
} from 'lucide-react';
import { messagePath, usePanel, useWorkspace, useWorkspaceActions } from '@/lib/workspace';
import { EmojiPicker, recent } from '@/components/emoji';
import { whisperTyping } from '@/lib/realtime';
import { BackCloses } from '@/lib/back';
import { inApp, inPhoneApp, newTab, usePlatform } from '@/lib/platform';
import { formatSize, upload } from '@/lib/uploads';
import type { Attachment, Message, User } from '@/types';
import { copy } from '@/lib/clipboard';
import { cn, isPhone } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Sheet, SheetContent, SheetTitle } from '@/components/ui/sheet';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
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

export const fast = { duration: 0.18, ease: [0.2, 0, 0, 1] as const };

const AVATAR_COLORS = ['#9B6B4E', '#4E6580', '#6E5A88', '#5F6F5E', '#7A5A5E', '#7A6A4A', '#4F6B64', '#8A5A6E'];
const avatarColor = (id: string) => AVATAR_COLORS[(Number(id) || id.length) % AVATAR_COLORS.length];

export function Avatar({
    user,
    size = 36,
    className,
    ws: from,
}: {
    user: Pick<User, 'id' | 'initials' | 'avatar'> & Partial<User>;
    size?: number;
    className?: string;
    ws?: string;
}) {
    const open = usePage().url.match(/^\/w\/([^/?#]+)/)?.[1];
    const ws = from ?? open;
    if (user.avatar && ws)
        return (
            <img
                alt=""
                src={`/w/${ws}/people/${user.id}/avatar?v=${user.avatar}`}
                className={cn('shrink-0 rounded-md bg-accent object-cover', className)}
                style={{ width: size, height: size }}
            />
        );
    return (
        <span
            aria-hidden
            className={cn(
                'inline-flex shrink-0 items-center justify-center rounded-md font-bold text-white select-none',
                className,
            )}
            style={{ width: size, height: size, background: avatarColor(user.id), fontSize: size > 28 ? 13 : 10 }}
        >
            {user.initials}
        </span>
    );
}

export function PresenceDot({ presence, className }: { presence: User['presence']; className?: string }) {
    return (
        <span
            role="img"
            aria-label={presence}
            data-presence={presence}
            className={cn(
                'inline-block size-2 shrink-0 rounded-full',
                presence === 'online'
                    ? 'bg-success'
                    : presence === 'ausente'
                      ? 'border-[1.5px] border-success'
                      : 'border-[1.5px] border-muted-foreground',
                className,
            )}
        />
    );
}

let replying: Message | null = null;
const replyListeners = new Set<() => void>();
export function setReplying(m: Message | null) {
    replying = m;
    replyListeners.forEach((l) => l());
    if (m) requestAnimationFrame(() => document.getElementById(`c-${m.convId}`)?.focus());
}
export const useReplying = () =>
    useSyncExternalStore(
        (l) => (replyListeners.add(l), () => replyListeners.delete(l)),
        () => replying,
    );

export function Quote({ q, onClose }: { q: NonNullable<Message['replyTo']>; onClose?: () => void }) {
    const s = useWorkspace();
    const who = s.user(q.userId);
    return (
        <fieldset
            className={cn(
                'relative mt-1 mb-2 max-w-xl min-w-0 border border-foreground/30 px-3.5 pt-1 pb-3 text-[0.9375rem] leading-normal hover:border-foreground/60',
                !onClose && 'w-fit min-w-[min(20rem,100%)]',
            )}
        >
            <legend className="-ml-1.5 flex max-w-full items-center gap-1.5 px-1.5 text-sm leading-5 font-semibold">
                <Avatar user={who} size={20} className="rounded-sm text-[8px]!" />
                <span className="truncate">{onClose ? `Respondendo a ${who.name}` : who.name}</span>
            </legend>
            <div className="flex items-start gap-2">
                <button
                    className="min-w-0 flex-1 text-left outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-ring"
                    onClick={() =>
                        document.getElementById(`m-${q.id}`)?.scrollIntoView({ block: 'center', behavior: 'smooth' })
                    }
                >
                    <span className="line-clamp-3 text-muted-foreground">
                        {q.text ? q.text.replace(/[`*_~]/g, '') : 'Mensagem apagada'}
                    </span>
                </button>
                {onClose && (
                    <button
                        aria-label="Cancelar resposta"
                        onClick={onClose}
                        className="relative z-10 p-0.5 hover:bg-accent max-md:-my-2 max-md:-mr-1.5 max-md:p-3"
                    >
                        <X className="size-3.5" />
                    </button>
                )}
            </div>
        </fieldset>
    );
}

export const hhmm = (ts: string) => new Date(ts).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
export function dayLabel(ts: string) {
    const d = new Date(ts),
        t = new Date();
    const diff = Math.round((new Date(t.toDateString()).getTime() - new Date(d.toDateString()).getTime()) / 864e5);
    if (diff === 0) return 'Hoje';
    if (diff === 1) return 'Ontem';
    return d.toLocaleDateString('pt-BR', { weekday: 'long', day: 'numeric', month: 'long' });
}
export function shortDay(ts: string) {
    const label = dayLabel(ts);
    if (label === 'Hoje' || label === 'Ontem') return label.toLowerCase();
    const recent = Date.now() - new Date(ts).getTime() < 6 * 864e5;
    return new Date(ts)
        .toLocaleDateString('pt-BR', recent ? { weekday: 'short' } : { day: 'numeric', month: 'short' })
        .replace(/ de |\./g, (x) => (x === '.' ? '' : ' '));
}
export const plain = (text: string) => text.replace(/[`*_~]/g, '').trim();
export const when = (ts: string) => `${dayLabel(ts).toLowerCase()} ${hhmm(ts)}`;

const escaped = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

// Longest names first, as on the server: "@Ana Paula" doesn't call "Ana".
function mentionPattern(users: User[], handles: string[]) {
    const names = users
        .map((u) => u.name)
        .filter(Boolean)
        .sort((a, b) => b.length - a.length)
        .map((name) => `${escaped(name)}(?![\\p{L}\\p{Nd}])`);
    return `@(?:${[...names, `(?:${['canal', ...handles].join('|')})(?![a-z0-9-])`].join('|')})`;
}

function inline(text: string, users: User[], meName: string, handles: string[]): ReactNode[] {
    const re = new RegExp(
        `(\\*\\*[^*]+\\*\\*|_[^_]+_|~[^~]+~|\`[^\`]+\`|${mentionPattern(users, handles)}|https?://\\S+)`,
        'gu',
    );
    return text.split(re).map((p, i) => {
        if (!p) return null;
        if (p.startsWith('**')) return <strong key={i}>{p.slice(2, -2)}</strong>;
        if (p.startsWith('_') && p.length > 2) return <em key={i}>{p.slice(1, -1)}</em>;
        if (p.startsWith('~') && p.length > 2) return <s key={i}>{p.slice(1, -1)}</s>;
        if (p.startsWith('`'))
            return (
                <code key={i} className="rounded bg-muted px-1 py-0.5 font-mono text-[0.85em] text-mention-foreground">
                    {p.slice(1, -1)}
                </code>
            );
        if (p.startsWith('@')) {
            const mine = p === `@${meName}` || p === '@canal';
            return (
                <span
                    key={i}
                    className={cn('rounded px-0.5 font-semibold text-mention-foreground', mine ? 'bg-mention' : '')}
                >
                    {p}
                </span>
            );
        }
        if (p.startsWith('http'))
            return (
                <a
                    key={i}
                    href={p}
                    {...newTab}
                    className="text-primary underline underline-offset-2 hover:no-underline"
                >
                    {p.replace(/^https?:\/\//, '')}
                </a>
            );
        return <Fragment key={i}>{p}</Fragment>;
    });
}
export function RichText({ text }: { text: string }) {
    const { members, me, groupHandles } = useWorkspace();
    const handles = groupHandles.map((g) => g.handle);
    return (
        <div className="text-[0.9375rem] leading-relaxed break-words whitespace-pre-wrap">
            {text.split(/```\n?([\s\S]*?)\n?```/).map((part, i) =>
                i % 2 ? (
                    <pre
                        key={i}
                        className="my-1 overflow-x-auto rounded-md border bg-muted px-3 py-2 font-mono text-[0.8rem] leading-6"
                    >
                        {part}
                    </pre>
                ) : (
                    <Fragment key={i}>{inline(part, members, me.name, handles)}</Fragment>
                ),
            )}
        </div>
    );
}

function linkedIn(m: Message) {
    const cards: { id: string; path: string; channel: string; text: string }[] = [];
    const text = m.text.replace(/https?:\/\/\S+#m-(\d+)/g, (url, id: string) => {
        const link = url.startsWith(`${location.origin}/w/`) && m.links?.find((l) => l.id === id);
        if (!link) return url;
        cards.push({ ...link, path: url.slice(location.origin.length) });
        return '';
    });
    return { cards, text: cards.length ? text.trim() : m.text };
}

export const fileIcon = { pdf: FileText, imagem: Image, planilha: FileSpreadsheet, texto: FileText };
type Sent = Pick<Message, 'userId' | 'convId' | 'ts'>;

export function ImageViewer({ a, by, m, onClose }: { a: Attachment; by: Sent; m?: Message; onClose: () => void }) {
    const s = useWorkspace();
    const [zoom, setZoom] = useState(1);
    const author = s.user(by.userId);
    const conv = s.conv(by.convId);
    const where = conv ? (conv.kind === 'canal' ? `#${conv.name}` : conv.name) : '';
    const src = `/w/${s.ws}/files/${a.id}`;
    const share = (m: Message) => {
        const url = `${location.origin}${messagePath(s.ws, m)}`;
        if (navigator.share) navigator.share({ title: a.name, url }).catch(() => {});
        else copy(url, 'Link copiado');
    };
    const tool =
        'flex h-10 items-center gap-2 rounded-lg bg-white/10 px-3 text-sm font-semibold text-white outline-none hover:bg-white/20 focus-visible:ring-2 focus-visible:ring-white/70';
    return (
        <DialogPrimitive.Root open onOpenChange={(o) => !o && onClose()}>
            <DialogPrimitive.Portal>
                <DialogPrimitive.Backdrop className="fixed inset-0 z-50 bg-stone-950/90" />
                <DialogPrimitive.Popup className="fixed inset-0 z-50 flex flex-col text-white outline-none">
                    <BackCloses />
                    <DialogPrimitive.Title className="sr-only">{a.name}</DialogPrimitive.Title>
                    <header className="flex items-center gap-3 p-4">
                        <DialogPrimitive.Close
                            aria-label="Fechar"
                            className={cn(tool, 'w-10 justify-center px-0 md:hidden')}
                        >
                            <X className="size-5" />
                        </DialogPrimitive.Close>
                        <Avatar user={author} size={40} />
                        <div className="min-w-0 flex-1">
                            <p className="truncate font-bold">{author.name}</p>
                            <p className="truncate text-xs text-white/70">
                                <span className="hidden md:inline">em </span>
                                {where} · {when(by.ts)}
                                <span className="hidden md:inline">
                                    {' '}
                                    · {a.name} · {formatSize(a.size)}
                                </span>
                            </p>
                        </div>
                        <div className="hidden items-center gap-2 md:flex">
                            <button
                                aria-label="Diminuir zoom"
                                className={cn(tool, 'w-10 justify-center px-0')}
                                onClick={() => setZoom((z) => Math.max(0.5, z - 0.25))}
                            >
                                <ZoomOut className="size-5" />
                            </button>
                            <button
                                aria-label="Aumentar zoom"
                                className={cn(tool, 'w-10 justify-center px-0')}
                                onClick={() => setZoom((z) => Math.min(3, z + 0.25))}
                            >
                                <ZoomIn className="size-5" />
                            </button>
                            {m && !m.parentId && (
                                <button className={tool} onClick={() => (onClose(), setReplying(m))}>
                                    <Reply className="size-4" />
                                    Responder
                                </button>
                            )}
                            {inPhoneApp() ? (
                                <a href={`${src}#share`} {...newTab} className={tool}>
                                    <Share className="size-4" />
                                    Compartilhar
                                </a>
                            ) : (
                                m && (
                                    <button className={tool} onClick={() => share(m)}>
                                        <Share className="size-4" />
                                        Compartilhar
                                    </button>
                                )
                            )}
                        </div>
                        <a
                            href={src}
                            download={inApp() ? undefined : a.name}
                            className={cn(tool, 'max-md:w-10 max-md:justify-center max-md:px-0')}
                        >
                            <Download className="size-4" />
                            <span className="max-md:sr-only">Baixar</span>
                        </a>
                        <DialogPrimitive.Close
                            aria-label="Fechar"
                            className={cn(tool, 'hidden w-10 justify-center px-0 md:flex')}
                        >
                            <X className="size-5" />
                        </DialogPrimitive.Close>
                    </header>
                    <div
                        className="flex min-h-0 flex-1 items-center justify-center overflow-auto p-2 md:px-16"
                        onClick={(e) => e.target === e.currentTarget && onClose()}
                    >
                        <img
                            src={src}
                            alt={a.name}
                            className="max-h-full max-w-full rounded-md object-contain transition-transform"
                            style={{ transform: `scale(${zoom})` }}
                        />
                    </div>
                    <footer className="flex flex-col items-center gap-3 p-4 text-sm text-white/80">
                        1 de 1 · {Math.round(zoom * 100)}%
                        <div className="flex gap-3 md:hidden">
                            {m && !m.parentId && (
                                <button className={tool} onClick={() => (onClose(), setReplying(m))}>
                                    <Reply className="size-4" />
                                    Responder
                                </button>
                            )}
                            {inPhoneApp() ? (
                                <a href={`${src}#share`} {...newTab} className={tool}>
                                    <Share className="size-4" />
                                    Compartilhar
                                </a>
                            ) : (
                                m && (
                                    <button className={tool} onClick={() => share(m)}>
                                        <Share className="size-4" />
                                        Compartilhar
                                    </button>
                                )
                            )}
                        </div>
                    </footer>
                </DialogPrimitive.Popup>
            </DialogPrimitive.Portal>
        </DialogPrimitive.Root>
    );
}

export function AttachmentCard({ a, by, m, sending }: { a: Attachment; by: Sent; m?: Message; sending?: boolean }) {
    const { ws } = useWorkspace();
    const [open, setOpen] = useState(false);
    const [loaded, setLoaded] = useState(false);
    const Icon = fileIcon[a.kind];
    if (a.kind === 'imagem' && !sending)
        return (
            <figure className="mt-1.5 w-fit max-w-full sm:max-w-md">
                {open && <ImageViewer a={a} by={by} m={m} onClose={() => setOpen(false)} />}
                <a
                    href={`/w/${ws}/files/${a.id}`}
                    {...newTab}
                    aria-label={`Abrir ${a.name}`}
                    onClick={(e) => (e.preventDefault(), setOpen(true))}
                >
                    <img
                        src={`/w/${ws}/files/${a.id}`}
                        alt={a.name}
                        loading="lazy"
                        onLoad={() => setLoaded(true)}
                        onError={() => setLoaded(true)}
                        className={cn(
                            'max-h-80 max-w-full rounded-lg border bg-muted object-contain',
                            !loaded && 'h-48 w-72 animate-pulse bg-accent text-transparent',
                        )}
                    />
                </a>
                <figcaption className="mt-1 flex items-center gap-1.5 text-xs text-muted-foreground">
                    <Image className="size-3.5" />
                    {a.name} · {formatSize(a.size)}
                </figcaption>
            </figure>
        );
    return (
        <div className="mt-1.5 flex w-full max-w-sm items-center gap-3 rounded-lg border bg-card p-2.5">
            <span className="flex size-9 items-center justify-center rounded-md bg-muted">
                <Icon className="size-4" />
            </span>
            <span className="min-w-0 flex-1">
                <span className="block truncate font-semibold">{a.name}</span>
                <span className="text-xs text-muted-foreground">
                    {a.kind.toUpperCase()} · {formatSize(a.size)}
                </span>
            </span>
            {!sending && inPhoneApp() && (
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Compartilhar ${a.name}`}
                    render={<a href={`/w/${ws}/files/${a.id}#share`} {...newTab} />}
                >
                    <Share />
                </Button>
            )}
            {!sending && (
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Baixar ${a.name}`}
                    render={<a href={`/w/${ws}/files/${a.id}`} {...newTab} />}
                >
                    <Download />
                </Button>
            )}
        </div>
    );
}

function IconAction({ label, onClick, children }: { label: string; onClick?: () => void; children: ReactNode }) {
    return (
        <Tooltip>
            <TooltipTrigger render={<Button variant="ghost" size="icon-sm" aria-label={label} onClick={onClick} />}>
                {children}
            </TooltipTrigger>
            <TooltipContent>{label}</TooltipContent>
        </Tooltip>
    );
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
                <SheetTitle className="sr-only">Ações da mensagem</SheetTitle>
                {s.can('react') && (
                    <div className="flex justify-between px-1 pt-1 pb-2">
                        {quick.map((e) => (
                            <button
                                key={e}
                                aria-label={`Reagir com ${e}`}
                                className={round}
                                onClick={close(() => act.react(m.id, e))}
                            >
                                {e}
                            </button>
                        ))}
                        <EmojiPicker
                            onPick={(e) => (act.react(m.id, e), onOpenChange(false))}
                            trigger={<button aria-label="Mais emojis" className={round} />}
                        >
                            <SmilePlus className="size-5" />
                        </EmojiPicker>
                    </div>
                )}
                {!inThread &&
                    item(
                        Reply,
                        'Responder',
                        close(() => setReplying(m)),
                    )}
                {!inThread &&
                    item(
                        MessageSquareReply,
                        'Responder na thread',
                        close(() => setPanel(`thread:${m.id}`)),
                    )}
                {item(
                    saved ? BookmarkCheck : Bookmark,
                    saved ? 'Remover dos salvos' : 'Salvar',
                    close(() => act.toggleSave(m.id)),
                )}
                {m.text && item(Copy, 'Copiar texto', copyAnd(m.text, 'Texto copiado'))}
                {item(Link2, 'Copiar link', copyAnd(`${location.origin}${messagePath(s.ws, m)}`, 'Link copiado'))}
                {s.can('pin_and_channel_mention') &&
                    item(
                        m.pinned ? PinOff : Pin,
                        m.pinned ? 'Desafixar do canal' : 'Fixar no canal',
                        close(() => act.togglePin(m.id)),
                    )}
                {mine && s.can('edit_own') && item(Pencil, 'Editar', close(onEdit))}
                {mine && s.can('edit_own') && item(Trash2, 'Excluir mensagem', close(onRemove), true)}
                {mine && !s.can('edit_own') && (
                    <p className="px-3 py-2 text-xs text-muted-foreground">
                        Editar e excluir estão desativados no seu perfil.
                    </p>
                )}
            </SheetContent>
        </Sheet>
    );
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
    const act = useWorkspaceActions();
    const author = s.user(m.userId);
    const [, setPanel] = usePanel();
    const [editing, setEditing] = useState(false);
    const [confirm, setConfirm] = useState(false);
    const [reacting, setReacting] = useState(false);
    const [menu, setMenu] = useState(false);
    const [sheet, setSheet] = useState(false);
    const press = useRef(0);
    const from = useRef(0);
    const replies = s.messages.filter((r) => r.parentId === m.id);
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
                !editing && 'max-md:select-none max-md:[-webkit-touch-callout:none]',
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
            onClickCapture={(e) => {
                if (press.current !== HELD || !e.currentTarget.contains(e.target as Node)) return;
                press.current = 0;
                e.preventDefault();
                e.stopPropagation();
            }}
            onContextMenu={(e) => {
                if (!e.currentTarget.contains(e.target as Node) || !held()) return;
                e.preventDefault();
                setSheet(true);
            }}
            onKeyDown={(e) => {
                if (e.target !== e.currentTarget) return;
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
                    onClick={() => setPanel(`perfil:${author.id}`)}
                    aria-label={`Ver perfil de ${author.name}`}
                >
                    <Avatar user={author} />
                </button>
            )}
            <div className="min-w-0 flex-1">
                {!compact && (
                    <div className="flex items-baseline gap-2">
                        <button className="font-bold hover:underline" onClick={() => setPanel(`perfil:${author.id}`)}>
                            {author.name}
                        </button>
                        <time dateTime={m.ts} className="text-xs text-muted-foreground">
                            {hhmm(m.ts)}
                        </time>
                        {m.edited && <span className="text-xs text-muted-foreground">(editada)</span>}
                        {m.pinned && (
                            <span className="flex items-center gap-1 text-xs text-muted-foreground">
                                <Pin className="size-3" />
                                fixada
                            </span>
                        )}
                    </div>
                )}
                {editing ? (
                    <Composer
                        initial={m.text}
                        autoFocus
                        submitLabel="Salvar"
                        onCancel={() => setEditing(false)}
                        onSubmit={(t) => (act?.edit(m.id, t), setEditing(false))}
                        placeholder="Editar mensagem"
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
                                    {l.channel || 'Mensagem direta'} · “{plain(l.text) || 'Arquivo'}”
                                </span>
                            </Link>
                        ))}
                    </>
                )}
                {m.attachments?.map((a) => (
                    <AttachmentCard key={a.id} a={a} by={m} m={m} sending={m.id.startsWith('local:')} />
                ))}
                {m.status === 'erro' && act && (
                    <p className="mt-1 flex items-center gap-1.5 text-xs text-destructive" role="alert">
                        <CircleAlert className="size-3.5" /> Não enviada.
                        <button className="font-semibold text-primary hover:underline" onClick={() => act?.retry(m.id)}>
                            Tentar de novo
                        </button>
                    </p>
                )}
                {m.status === 'fila' && (
                    <p className="mt-1 flex items-center gap-1.5 text-xs text-muted-foreground">
                        <Clock className="size-3.5" /> Na fila, sai quando a conexão voltar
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
                                        aria-label="Adicionar reação"
                                        className="flex size-6 items-center justify-center rounded-full max-md:size-9 text-muted-foreground outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring"
                                    />
                                }
                            >
                                <SmilePlus className="size-4 max-md:size-5" />
                            </EmojiPicker>
                        )}
                    </div>
                )}
                {!inThread && replies.length > 0 && (
                    <button
                        onClick={() => setPanel(`thread:${m.id}`)}
                        className="mt-1 flex items-center gap-2 rounded-md py-0.5 pr-2 text-left max-md:min-h-9 hover:bg-card focus-visible:ring-2 focus-visible:ring-ring outline-none"
                    >
                        <span className="flex -space-x-0.5">
                            {[...new Set(replies.map((r) => r.userId))].slice(0, 3).map((u) => (
                                <Avatar key={u} user={s.user(u)} size={20} />
                            ))}
                        </span>
                        <span className="text-[0.8rem] font-semibold text-primary">
                            {replies.length} {replies.length === 1 ? 'resposta' : 'respostas'}
                        </span>
                        <span className="text-xs text-muted-foreground">Última {when(replies.at(-1)!.ts)}</span>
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
                            trigger={<Button variant="ghost" size="icon-sm" aria-label="Reagir" title="Reagir" />}
                        >
                            <SmilePlus />
                        </EmojiPicker>
                    )}
                    {!inThread && (
                        <IconAction label="Responder (Q)" onClick={() => setReplying(m)}>
                            <Reply />
                        </IconAction>
                    )}
                    {!inThread && (
                        <IconAction label="Responder na thread (R)" onClick={() => setPanel(`thread:${m.id}`)}>
                            <MessageSquareReply />
                        </IconAction>
                    )}
                    <IconAction
                        label={saved ? 'Remover dos salvos (S)' : 'Salvar (S)'}
                        onClick={() => act.toggleSave(m.id)}
                    >
                        {saved ? <BookmarkCheck className="text-primary" /> : <Bookmark />}
                    </IconAction>
                    <DropdownMenu open={menu} onOpenChange={setMenu}>
                        <DropdownMenuTrigger render={<Button variant="ghost" size="icon-sm" aria-label="Mais ações" />}>
                            <MoreHorizontal />
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end" className="w-52">
                            {s.can('pin_and_channel_mention') && (
                                <DropdownMenuItem onClick={() => act.togglePin(m.id)}>
                                    {m.pinned ? (
                                        <>
                                            <PinOff />
                                            Desafixar do canal
                                        </>
                                    ) : (
                                        <>
                                            <Pin />
                                            Fixar no canal
                                        </>
                                    )}
                                </DropdownMenuItem>
                            )}
                            <DropdownMenuItem
                                onClick={() => copy(`${location.origin}${messagePath(s.ws, m)}`, 'Link copiado')}
                            >
                                <Link2 />
                                Copiar link
                            </DropdownMenuItem>
                            {mine && s.can('edit_own') && (
                                <>
                                    <DropdownMenuItem onClick={() => setEditing(true)}>
                                        <Pencil />
                                        Editar <kbd className="ml-auto text-xs text-muted-foreground">E</kbd>
                                    </DropdownMenuItem>
                                    <DropdownMenuSeparator />
                                    <DropdownMenuItem variant="destructive" onClick={() => setConfirm(true)}>
                                        <Trash2 />
                                        Excluir mensagem
                                    </DropdownMenuItem>
                                </>
                            )}
                            {mine && !s.can('edit_own') && (
                                <p className="px-2 py-1.5 text-xs text-muted-foreground">
                                    Editar e excluir estão desativados no seu perfil.
                                </p>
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
                        <AlertDialogTitle>Excluir esta mensagem?</AlertDialogTitle>
                        <AlertDialogDescription>
                            Ela some para todos
                            {replies.length ? `, junto com as ${replies.length} respostas da thread` : ''}. Não dá para
                            desfazer.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Cancelar</AlertDialogCancel>
                        <AlertDialogAction variant="destructive" onClick={() => act?.remove(m.id)}>
                            <Trash2 />
                            Excluir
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
                            <div id="novas" role="separator" className="flex items-center gap-3 px-4 py-1">
                                <span className="h-px flex-1 bg-primary" />
                                <span className="text-xs font-semibold text-primary">Novas mensagens</span>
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

const wrapWith = (el: HTMLTextAreaElement, a: string, b = a) => {
    const { selectionStart: s, selectionEnd: e, value } = el;
    return { value: value.slice(0, s) + a + value.slice(s, e) + b + value.slice(e), cursor: e + a.length };
};
type Pending = Attachment & { key: string; progress: number };

const kindOf = (f: File): Attachment['kind'] =>
    f.type.startsWith('image')
        ? 'imagem'
        : f.name.endsWith('.pdf')
          ? 'pdf'
          : /\.(xlsx?|csv|ods)$/.test(f.name)
            ? 'planilha'
            : 'texto';

export function Composer({
    convId,
    draftKey,
    initial = '',
    placeholder,
    onSubmit,
    onCancel,
    submitLabel = 'Enviar',
    autoFocus,
    compact,
}: {
    convId?: string;
    draftKey?: string;
    initial?: string;
    placeholder: string;
    onSubmit: (text: string, files?: Attachment[]) => void;
    onCancel?: () => void;
    submitLabel?: string;
    autoFocus?: boolean;
    compact?: boolean;
}) {
    const s = useWorkspace();
    const act = useWorkspaceActions();
    const ref = useRef<HTMLTextAreaElement>(null);
    const fileRef = useRef<HTMLInputElement>(null);
    const [text, setText] = useState(draftKey ? (s.drafts[draftKey] ?? initial) : initial);
    const [files, setFiles] = useState<Pending[]>([]);
    const uploading = files.some((f) => !f.id);
    const { maxFileMb } = usePlatform();
    const canAttach = !!convId && s.can('attachments');
    const add = (list: File[]) => {
        for (const f of list) {
            if (f.size > maxFileMb * 1024 * 1024) {
                toast.error(`${f.name}: o arquivo passa do limite de ${maxFileMb} MB.`);
                continue;
            }
            const key = crypto.randomUUID();
            const patch = (change: Partial<Pending>) =>
                setFiles((x) => x.map((y) => (y.key === key ? { ...y, ...change } : y)));
            setFiles((x) => [...x, { key, id: '', name: f.name, size: f.size, kind: kindOf(f), progress: 0 }]);
            upload(s.ws, convId!, f, (progress) => patch({ progress }))
                .then((id) => patch({ id, progress: 100 }))
                .catch((e: Error) => {
                    toast.error(`${f.name}: ${e.message}`);
                    setFiles((x) => x.filter((y) => y.key !== key));
                });
        }
    };
    const [mention, setMention] = useState<string | null>(null);
    const matches =
        mention !== null
            ? [
                  ...(convId && s.conv(convId)?.kind === 'canal' && s.can('pin_and_channel_mention')
                      ? [{ text: 'canal', name: '@canal', sub: 'Avisa todos do canal' }]
                      : []),
                  ...s.members.map((u) => ({ text: u.name, name: u.name, sub: u.title, user: u })),
                  ...s.groupHandles.map((g) => ({ text: g.handle, name: `@${g.handle}`, sub: `Grupo ${g.name}` })),
              ]
                  .filter((o) => `${o.name} ${o.sub}`.toLowerCase().includes(mention.toLowerCase()))
                  .slice(0, 6)
            : [];
    const [hi, setHi] = useState(0);

    const update = (v: string) => {
        setText(v);
        if (draftKey) act?.setDraft(draftKey, v);
        if (draftKey && !draftKey.startsWith('thread:') && v) whisperTyping(draftKey, s.me);
        const m = v.slice(0, ref.current?.selectionStart ?? v.length).match(/@([\p{L}\p{N} -]{0,20})$/u);
        setMention(m ? m[1] : null);
        setHi(0);
    };
    const fmt = (a: string, b?: string) => {
        const el = ref.current!;
        const r = wrapWith(el, a, b);
        update(r.value);
        requestAnimationFrame(() => (el.focus(), el.setSelectionRange(r.cursor, r.cursor)));
    };
    const pick = (o: { text: string }) => {
        const el = ref.current!;
        const before = text.slice(0, el.selectionStart).replace(/@[\p{L}\p{N} -]*$/u, `@${o.text} `);
        update(before + text.slice(el.selectionStart));
        setMention(null);
        el.focus();
    };
    const submit = () => {
        if ((!text.trim() && !files.length) || uploading) return;
        onSubmit(
            text.trim(),
            files.length ? files.map(({ id, name, size, kind }) => ({ id, name, size, kind })) : undefined,
        );
        setText('');
        setFiles([]);
    };

    return (
        <div className="relative">
            {matches.length > 0 && (
                <ul
                    role="listbox"
                    aria-label="Mencionar"
                    className="absolute bottom-full left-0 z-20 mb-1 w-72 rounded-lg border bg-popover p-1 shadow-md"
                >
                    {matches.map((o, i) => (
                        <li key={o.name} role="option" aria-selected={i === hi}>
                            <button
                                onMouseDown={(e) => (e.preventDefault(), pick(o))}
                                className={cn(
                                    'flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left',
                                    i === hi && 'bg-accent',
                                )}
                            >
                                {'user' in o ? (
                                    <Avatar user={o.user} size={22} />
                                ) : (
                                    <UsersRound className="mx-[3px] size-4 shrink-0 text-muted-foreground" />
                                )}
                                <span className="font-medium whitespace-nowrap">{o.name}</span>
                                <span className="truncate text-xs text-muted-foreground">{o.sub}</span>
                            </button>
                        </li>
                    ))}
                </ul>
            )}
            <div
                onDragOver={(e) => canAttach && e.dataTransfer.types.includes('Files') && e.preventDefault()}
                onDrop={(e) => {
                    if (!canAttach || !e.dataTransfer.files.length) return;
                    e.preventDefault();
                    add([...e.dataTransfer.files]);
                }}
                className={cn(
                    'relative rounded-lg border border-input bg-card focus-within:border-muted-foreground focus-within:ring-2 focus-within:ring-ring/25',
                    !compact &&
                        'max-md:flex max-md:flex-wrap max-md:items-end max-md:gap-1.5 max-md:border-0 max-md:bg-transparent max-md:focus-within:ring-0',
                )}
            >
                {!compact && (
                    <div
                        className="flex gap-0.5 border-b px-1.5 py-1 max-md:hidden"
                        role="toolbar"
                        aria-label="Formatação"
                    >
                        <IconAction label="Negrito" onClick={() => fmt('**')}>
                            <Bold />
                        </IconAction>
                        <IconAction label="Itálico" onClick={() => fmt('_')}>
                            <Italic />
                        </IconAction>
                        <IconAction label="Riscado" onClick={() => fmt('~')}>
                            <Strikethrough />
                        </IconAction>
                        <IconAction label="Link" onClick={() => fmt('https://', '')}>
                            <Link2 />
                        </IconAction>
                        <IconAction label="Lista" onClick={() => fmt('\n- ', '')}>
                            <List />
                        </IconAction>
                        <IconAction label="Lista numerada" onClick={() => fmt('\n1. ', '')}>
                            <ListOrdered />
                        </IconAction>
                        <IconAction label="Código" onClick={() => fmt('`')}>
                            <Code />
                        </IconAction>
                        <IconAction label="Bloco de código" onClick={() => fmt('\n```\n', '\n```\n')}>
                            <SquareCode />
                        </IconAction>
                    </div>
                )}
                <label className="sr-only" htmlFor={`c-${draftKey ?? 'edit'}`}>
                    {placeholder}
                </label>
                <textarea
                    id={`c-${draftKey ?? 'edit'}`}
                    ref={ref}
                    autoFocus={autoFocus}
                    rows={compact ? 1 : 2}
                    value={text}
                    placeholder={placeholder}
                    onChange={(e) => update(e.target.value)}
                    onPaste={(e) => {
                        if (!canAttach || !e.clipboardData.files.length) return;
                        e.preventDefault();
                        add([...e.clipboardData.files]);
                    }}
                    onKeyDown={(e) => {
                        if (matches.length) {
                            if (e.key === 'ArrowDown')
                                return (e.preventDefault(), setHi((h) => (h + 1) % matches.length));
                            if (e.key === 'ArrowUp')
                                return (e.preventDefault(), setHi((h) => (h - 1 + matches.length) % matches.length));
                            if (e.key === 'Enter' || e.key === 'Tab') return (e.preventDefault(), pick(matches[hi]));
                            if (e.key === 'Escape') return setMention(null);
                        }
                        if (e.key === 'Escape' && onCancel) return onCancel();
                        if (e.key === 'Enter' && (e.ctrlKey || e.metaKey || (!e.shiftKey && s.prefs.enterSends))) {
                            e.preventDefault();
                            submit();
                        }
                        if (e.key === 'b' && (e.ctrlKey || e.metaKey)) {
                            e.preventDefault();
                            fmt('**');
                        }
                        if (e.key === 'i' && (e.ctrlKey || e.metaKey)) {
                            e.preventDefault();
                            fmt('_');
                        }
                    }}
                    className={cn(
                        'block max-h-60 w-full resize-none bg-transparent px-3 py-2.5 text-base outline-none md:text-[0.9375rem] placeholder:text-muted-foreground field-sizing-content',
                        compact && 'pr-20 max-md:pr-24',
                        !compact &&
                            'max-md:order-2 max-md:w-auto max-md:flex-1 max-md:rounded-3xl max-md:border max-md:border-input max-md:bg-card max-md:px-4',
                    )}
                />
                {files.length > 0 && (
                    <div className="flex flex-wrap gap-2 px-3 pb-2">
                        {files.map((f) => (
                            <span
                                key={f.key}
                                className="flex items-center gap-1.5 rounded-md border bg-muted px-2 py-1 text-xs"
                            >
                                <Paperclip className="size-3" />
                                {f.name}
                                <span className="text-muted-foreground" aria-live="polite">
                                    {f.id ? formatSize(f.size) : `enviando ${f.progress}%`}
                                </span>
                                <button
                                    aria-label={`Remover ${f.name}`}
                                    className="max-md:-my-1 max-md:-mr-2 max-md:p-3"
                                    onClick={() => setFiles((x) => x.filter((y) => y.key !== f.key))}
                                >
                                    <X className="size-3" />
                                </button>
                            </span>
                        ))}
                    </div>
                )}
                <div
                    className={cn(
                        'flex items-center justify-between px-1.5 pb-1.5',
                        !compact && 'max-md:contents',
                        compact && 'absolute right-1 bottom-0.5 max-md:pb-0',
                    )}
                >
                    <div
                        className={cn(
                            'flex gap-0.5 max-md:order-1',
                            !compact && 'max-md:pb-0.5',
                            !compact && canAttach && 'max-md:-ml-3',
                        )}
                    >
                        {canAttach && (
                            <IconAction label="Anexar arquivo" onClick={() => fileRef.current?.click()}>
                                <Plus />
                            </IconAction>
                        )}
                        {!compact && (
                            <span className="contents max-md:hidden">
                                <IconAction label="Mencionar" onClick={() => fmt('@', '')}>
                                    <AtSign />
                                </IconAction>
                                <EmojiPicker
                                    onPick={(e) => fmt(e, '')}
                                    trigger={<Button variant="ghost" size="icon-sm" aria-label="Emoji" title="Emoji" />}
                                >
                                    <Smile />
                                </EmojiPicker>
                            </span>
                        )}
                        <input
                            ref={fileRef}
                            type="file"
                            multiple
                            hidden
                            onChange={(e) => {
                                add([...(e.target.files ?? [])]);
                                e.target.value = '';
                            }}
                        />
                    </div>
                    <div className={cn('flex gap-1.5 max-md:order-3', onCancel && 'max-md:w-full max-md:justify-end')}>
                        {onCancel && (
                            <Button variant="outline" size="sm" onClick={onCancel}>
                                Cancelar
                            </Button>
                        )}
                        {compact ? (
                            <Button
                                variant="ghost"
                                size="icon-sm"
                                aria-label={submitLabel}
                                onClick={submit}
                                disabled={(!text.trim() && !files.length) || uploading}
                            >
                                <SendHorizontal />
                            </Button>
                        ) : (
                            <Button
                                size="sm"
                                className={cn(submitLabel === 'Enviar' && 'max-md:size-11 max-md:rounded-full')}
                                aria-label={submitLabel}
                                onClick={submit}
                                disabled={(!text.trim() && !files.length) || uploading}
                            >
                                {submitLabel === 'Enviar' && <SendHorizontal />}
                                <span className={cn(submitLabel === 'Enviar' && 'max-md:sr-only')}>{submitLabel}</span>
                            </Button>
                        )}
                    </div>
                </div>
            </div>
        </div>
    );
}

export function EmptyState({
    icon: Icon,
    title,
    children,
    action,
}: {
    icon: typeof Bold;
    title: string;
    children: ReactNode;
    action?: ReactNode;
}) {
    return (
        <div className="flex flex-1 flex-col items-center justify-center gap-2 p-10 text-center">
            <Icon className="size-7 text-muted-foreground" aria-hidden />
            <h2 className="text-base font-bold">{title}</h2>
            <p className="max-w-xs text-muted-foreground">{children}</p>
            {action && <div className="mt-2">{action}</div>}
        </div>
    );
}

export function PageHeader({
    title,
    sub,
    back,
    children,
}: {
    title: string;
    sub?: string;
    back?: string;
    children?: ReactNode;
}) {
    return (
        <header className="flex min-h-13 items-center gap-3 border-b px-4 py-2 max-md:min-h-14 max-md:flex-wrap max-md:gap-y-1.5 max-md:py-1.5">
            {back && (
                <Button
                    variant="ghost"
                    size="icon-sm"
                    className="-mr-1 -ml-2 md:hidden"
                    aria-label="Voltar"
                    render={<Link href={back} />}
                >
                    <ArrowLeft />
                </Button>
            )}
            <div className="min-w-0 flex-1 max-md:basis-40">
                <h1 className="truncate text-[0.95rem] font-bold">{title}</h1>
                {sub && <p className="truncate text-xs text-muted-foreground">{sub}</p>}
            </div>
            {children}
        </header>
    );
}

export function ConvLink({ id }: { id: string }) {
    const s = useWorkspace();
    const c = s.conv(id);
    if (!c) return null;
    return (
        <Link href={`/w/${s.ws}/c/${id}`} className="text-primary hover:underline">
            {c.kind === 'canal' ? `#${c.name}` : c.name}
        </Link>
    );
}

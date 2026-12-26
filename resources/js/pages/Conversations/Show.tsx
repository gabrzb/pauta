import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { Link, router } from '@inertiajs/react';
import { Archive, ArrowDown, ArrowLeft, BellOff, Hash, Info, Loader2, Lock, Pin, Users } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Avatar } from '@/components/avatar';
import { Composer } from '@/components/composer';
import { MessageList } from '@/components/messages';
import { EmptyState } from '@/components/page';
import { Quote, setReplying, useReplying } from '@/components/reply';
import { MentionsInbox } from '@/components/mentions';
import { Monogram } from '@/components/monogram';
import { convLabel, lastConversation, usePanel, useWorkspace, useWorkspaceActions } from '@/lib/workspace';
import { useTypists } from '@/lib/realtime';
import type { Conversation } from '@/types';

interface Props {
    conversation: Conversation | null;
    access: 'member' | 'outside' | 'denied';
    older?: number;
    newer?: boolean;
    unread?: number;
}

const longDate = (day?: string) =>
    day ? new Date(`${day}T12:00`).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' }) : '';

function Kbd({ children, className }: { children: string; className?: string }) {
    return (
        <kbd
            className={`rounded border bg-card px-1.5 py-px font-mono text-[10px] font-semibold text-foreground ${className ?? ''}`}
        >
            {children}
        </kbd>
    );
}

export default function Show({ conversation: c, access, older = 0, newer = false, unread = 0 }: Props) {
    const s = useWorkspace();
    const act = useWorkspaceActions();
    const [, openPanel] = usePanel();
    const end = useRef<HTMLDivElement>(null);
    const atEnd = useRef(true);
    // The message a link opened at, kept in view while pictures load until the reader scrolls.
    const anchor = useRef<HTMLElement | null>(null);
    // Kept from the opening: any later answer from the server already finds everything read.
    const [firstUnread] = useState(unread);
    const [away, setAway] = useState(false);
    const [missed, setMissed] = useState(false);
    const [loadingOlder, setLoadingOlder] = useState(false);
    const kept = useRef<{ el: HTMLElement; top: number } | null>(null);
    const log = useRef<HTMLDivElement>(null);
    const id = c?.id ?? '';
    const list = s.messages.filter((m) => m.convId === id && !m.parentId);
    const pinned = list.filter((m) => m.pinned);
    const typists = useTypists(id);
    const replying = useReplying();
    const quote = replying?.convId === id ? replying : null;

    const lastRange = useRef(0);
    const measure = () => {
        const el = log.current;
        if (!el) return;
        const left = el.scrollHeight - el.scrollTop - el.clientHeight;
        const range = el.scrollHeight - el.clientHeight;
        if (left < 80) atEnd.current = true;
        else if (range === lastRange.current) atEnd.current = false;
        lastRange.current = range;
        setAway(left > 300);
        if (atEnd.current) setMissed(false);
    };
    const toEnd = () => {
        anchor.current = null;
        end.current?.scrollIntoView({ block: 'end' });
    };

    // scrollIntoView returns a Promise in recent Chromium; React would call it as the effect's cleanup.
    useEffect(() => {
        const linked = location.hash.startsWith('#m-') && document.getElementById(location.hash.slice(1));
        const target = linked || document.getElementById('new-messages');
        anchor.current = target;
        if (target) {
            target.scrollIntoView({ block: 'center' });
            if (linked) linked.focus({ preventScroll: true });
            // Where it opens may take no scrolling, so no scroll event either.
            atEnd.current = false;
            measure();
        } else end.current?.scrollIntoView({ block: 'end' });
        if (access === 'member' && id) lastConversation.set(s.ws, id);
    }, [id]);

    const firstId = list[0]?.id;
    useLayoutEffect(() => {
        if (!kept.current || !log.current) return;
        log.current.scrollTop += kept.current.el.offsetTop - kept.current.top;
        kept.current = null;
    }, [firstId]);

    const lastId = list.at(-1)?.id;
    useEffect(() => {
        if (!log.current) return;
        const watch = new ResizeObserver(() => {
            if (anchor.current) anchor.current.scrollIntoView({ block: 'center' });
            else if (atEnd.current) end.current?.scrollIntoView({ block: 'end' });
        });
        [log.current, ...log.current.children].forEach((el) => watch.observe(el));
        return () => watch.disconnect();
    }, [id, lastId]);

    const newest = useRef(0);
    useEffect(() => {
        if (atEnd.current || lastId?.startsWith('local:')) toEnd();
        else if (newest.current && Number(lastId) > newest.current) setMissed(true);
        newest.current = Math.max(newest.current, Number(lastId) || 0);
    }, [lastId]);

    if (access === 'denied' || !c)
        return (
            <EmptyState icon={Lock} title="Sem acesso a este canal">
                Seu perfil só permite os canais do seu grupo. Peça acesso ao responsável.
            </EmptyState>
        );
    if (access === 'outside')
        return (
            <EmptyState
                icon={Hash}
                title={`Você não está em #${c.name}`}
                action={
                    !c.archived && (
                        <Button onClick={() => router.post(`/w/${s.ws}/c/${c.id}/members`)}>Entrar no canal</Button>
                    )
                }
            >
                {c.topic}
            </EmptyState>
        );

    const other = c.kind === 'dm' ? s.user(c.members.find((m) => m !== s.me.id) ?? '') : null;
    const label = convLabel(c);
    const details = other ? `profile:${other.id}` : `details:${id}`;
    const first = other ?? s.user(c.members.find((m) => m !== s.me.id) ?? '');
    return (
        <>
            <header className="flex h-13 max-md:h-14 shrink-0 items-center gap-2 border-b px-2 md:px-4">
                <Button
                    variant="ghost"
                    size="icon-sm"
                    className="md:hidden"
                    aria-label="Voltar"
                    render={<Link href={`/w/${s.ws}${c.kind === 'channel' || s.isRestricted ? '' : '/dms'}`} />}
                >
                    <ArrowLeft />
                </Button>
                <div className={c.kind === 'channel' ? 'min-w-0 sm:shrink-0' : 'min-w-0'}>
                    <h1 className="flex items-center gap-1 text-[0.95rem] font-bold">
                        {c.kind === 'channel' ? (
                            <>
                                {c.private ? (
                                    <Lock className="size-4 shrink-0" />
                                ) : (
                                    <Hash className="size-4 shrink-0" />
                                )}
                                <span className="truncate">{c.name}</span>
                            </>
                        ) : (
                            <button
                                onClick={() => openPanel(details)}
                                title={other ? 'Ver perfil' : 'Ver detalhes'}
                                className="group flex min-w-0 items-center gap-2.5 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-ring"
                            >
                                <Avatar user={first} size={30} />
                                <span className="truncate group-hover:underline">{c.name || first.name}</span>
                            </button>
                        )}
                        {c.muted && <BellOff className="size-3.5 text-muted-foreground" aria-label="silenciado" />}
                    </h1>
                    {c.kind === 'channel' && (
                        <p className="text-xs text-muted-foreground sm:hidden">
                            {c.members.length} {c.members.length === 1 ? 'membro' : 'membros'}
                        </p>
                    )}
                </div>
                {c.kind === 'channel' ? (
                    <p className="hidden min-w-0 flex-1 truncate text-muted-foreground sm:block">
                        {c.topic || `${c.members.length} ${c.members.length === 1 ? 'pessoa' : 'pessoas'}`}
                    </p>
                ) : (
                    !s.isRestricted && (
                        <span className="flex h-[22px] shrink-0 items-center gap-1.5 rounded-md bg-muted pr-2 pl-1 text-xs font-semibold max-sm:hidden">
                            <Monogram ws={s.ws} size={16} />
                            {s.workspace.name}
                        </span>
                    )
                )}
                <div className="ml-auto flex items-center gap-1">
                    {!other && (
                        <Button
                            variant="outline"
                            size="sm"
                            className="max-sm:hidden"
                            onClick={() => openPanel(details)}
                            aria-label={`Detalhes, ${c.members.length} ${c.members.length === 1 ? 'membro' : 'membros'}`}
                            title="Detalhes: membros, fixadas e arquivos"
                        >
                            <Users />
                            {c.members.length}
                        </Button>
                    )}
                    {c.kind === 'channel' && (
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            className="max-sm:hidden"
                            aria-label="Mensagens fixadas"
                            title="Mensagens fixadas"
                            onClick={() => openPanel(`pinned:${id}`)}
                        >
                            <Pin />
                        </Button>
                    )}
                    <MentionsInbox />
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        className="sm:hidden"
                        aria-label={other ? 'Ver perfil' : 'Detalhes'}
                        onClick={() => openPanel(details)}
                    >
                        <Info />
                    </Button>
                </div>
            </header>
            {pinned.length > 0 && (
                <button
                    onClick={() => openPanel(`pinned:${id}`)}
                    className="flex shrink-0 items-center gap-2 truncate border-b bg-muted px-4 max-sm:hidden py-1.5 text-left text-xs hover:bg-accent"
                >
                    <Pin className="size-3" />
                    <strong>
                        {pinned.length} {pinned.length === 1 ? 'fixada' : 'fixadas'}
                    </strong>
                    <span className="truncate text-muted-foreground">
                        · {pinned.map((m) => m.text.split(/\n|: /)[0].replace(/\*\*/g, '').slice(0, 48)).join('  ·  ')}
                    </span>
                </button>
            )}
            <div
                ref={log}
                className="flex min-h-0 flex-1 touch-pan-y flex-col overflow-y-auto [overflow-anchor:none]"
                role="log"
                aria-label={`Mensagens em ${label}`}
                onScroll={measure}
                onWheel={() => (anchor.current = null)}
                onPointerDown={() => (anchor.current = null)}
                onKeyDown={() => (anchor.current = null)}
            >
                {older > 0 && (
                    <div className="flex justify-center pt-4">
                        <Button
                            variant="outline"
                            size="sm"
                            disabled={loadingOlder}
                            onClick={() => {
                                const el = document.getElementById(`m-${firstId}`);
                                kept.current = el && { el, top: el.offsetTop };
                                router.reload({
                                    data: { from: older },
                                    only: ['messages', 'older', 'newer', 'olderReplies', 'newerReplies'],
                                    onStart: () => setLoadingOlder(true),
                                    onFinish: () => setLoadingOlder(false),
                                });
                            }}
                        >
                            {loadingOlder && <Loader2 className="animate-spin" />}
                            Mensagens anteriores
                        </Button>
                    </div>
                )}
                <div className={older > 0 ? 'hidden' : 'mt-auto px-4 pt-8 pb-4'}>
                    {other ? <Avatar user={other} size={56} /> : null}
                    <h2 className="mt-2 text-xl font-bold">{label}</h2>
                    <p className="text-muted-foreground">
                        {c.kind === 'channel' ? (
                            <>
                                Criado por {s.user(c.createdBy ?? '').name} em {longDate(c.createdAt)}. {c.description}
                            </>
                        ) : other ? (
                            <>
                                Início da conversa com {other.name}. {other.title}
                                {other.title && '.'}
                            </>
                        ) : (
                            <>Conversa em grupo com {c.name}.</>
                        )}
                    </p>
                </div>
                {list.length === 0 && (
                    <p className="px-4 pb-4 text-muted-foreground">Nenhuma mensagem ainda. Escreva a primeira.</p>
                )}
                <MessageList list={list} unread={firstUnread} />
                {newer && (
                    <div className="flex justify-center py-4">
                        <Button variant="outline" size="sm" render={<Link href={`/w/${s.ws}/c/${id}`} />}>
                            Ir para as mensagens recentes
                        </Button>
                    </div>
                )}
                <div ref={end} className="h-2" />
            </div>
            <div className="relative shrink-0 px-4 pb-3 md:pb-4">
                {!newer && (away || missed) && (
                    <Button
                        variant={missed ? 'default' : 'outline'}
                        size="sm"
                        className="absolute -top-9 left-1/2 z-10 -translate-x-1/2 shadow-sm"
                        onClick={toEnd}
                    >
                        <ArrowDown />
                        {missed ? 'Novas mensagens' : 'Ir para o fim'}
                    </Button>
                )}
                {c.archived ? (
                    <div className="flex items-center gap-3 rounded-lg border bg-muted px-3 py-2.5 text-muted-foreground">
                        <Archive className="size-4" />
                        <span className="flex-1">Este canal está arquivado. Ninguém pode enviar mensagens.</span>
                        {s.isAdmin && (
                            <Button
                                size="sm"
                                variant="outline"
                                onClick={() => router.delete(`/w/${s.ws}/c/${id}/archive`)}
                            >
                                Restaurar
                            </Button>
                        )}
                    </div>
                ) : (
                    <>
                        <p
                            className="flex h-5 items-center gap-1.5 px-1 text-[11px] text-muted-foreground"
                            aria-live="polite"
                        >
                            {typists.length > 0 && (
                                <>
                                    <span className="flex gap-0.5" aria-hidden>
                                        {[0, 200, 400].map((delay) => (
                                            <span
                                                key={delay}
                                                className="size-1 rounded-full bg-muted-foreground motion-safe:animate-typing"
                                                style={{ animationDelay: `${delay}ms` }}
                                            />
                                        ))}
                                    </span>
                                    <span>
                                        <strong className="font-semibold text-foreground">{typists.join(', ')}</strong>{' '}
                                        {typists.length === 1 ? 'está' : 'estão'} digitando…
                                    </span>
                                </>
                            )}
                        </p>
                        {quote && (
                            <Quote
                                q={{ id: quote.id, userId: quote.userId, text: quote.text }}
                                onClose={() => setReplying(null)}
                            />
                        )}
                        <Composer
                            key={id}
                            convId={id}
                            draftKey={id}
                            placeholder={
                                c.kind === 'channel'
                                    ? `Mensagem em ${label}`
                                    : other
                                      ? `Mensagem para ${label}`
                                      : 'Mensagem para o grupo'
                            }
                            onSubmit={(t, f) => {
                                const reply = quote
                                    ? { id: quote.id, userId: quote.userId, text: quote.text }
                                    : undefined;
                                const send = () => act?.send(id, t, undefined, f, reply);
                                if (newer) router.visit(`/w/${s.ws}/c/${id}`, { onSuccess: send });
                                else send();
                                setReplying(null);
                            }}
                        />
                        <p className="mt-1 hidden text-[11px] text-muted-foreground md:block">
                            {s.prefs.enterSends ? (
                                <>
                                    <Kbd>Enter</Kbd> envia <Kbd className="ml-2">Shift</Kbd> <Kbd>Enter</Kbd> quebra
                                    linha
                                </>
                            ) : (
                                <>
                                    <Kbd>Ctrl</Kbd> <Kbd>Enter</Kbd> envia
                                </>
                            )}
                        </p>
                    </>
                )}
            </div>
        </>
    );
}

import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { ArrowLeft, Hash, Lock, LogOut, Paperclip, SendHorizontal } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { cn } from '@/lib/utils';
import { reason } from './form';
import { Server, type Conversation, type Inbox, type Info, type Me, type Message, type Messages } from './mygo';
import { connect, type Live } from './realtime';

const time = new Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' });
const day = new Intl.DateTimeFormat('pt-BR', { day: 'numeric', month: 'long' });

export function Chat({ info, onLogout }: { info: Info; onLogout: () => void }) {
    const [me, setMe] = useState<Me>();
    const [slug, setSlug] = useState<string>();
    const [inbox, setInbox] = useState<Inbox>();
    const [openId, setOpenId] = useState<string>();
    const [live, setLive] = useState<Live>();
    const [error, setError] = useState<string>();

    const loadMe = useCallback(async () => {
        try {
            const next = await Server.me();
            setMe(next);
            setSlug((current) => current ?? next.workspaces[0]?.slug);
            setError(undefined);
        } catch (err) {
            setError(reason(err));
        }
    }, []);
    const loadInbox = useCallback(async () => {
        if (!slug) return;
        try {
            setInbox(await Server.inbox(slug));
            setError(undefined);
        } catch (err) {
            setError(reason(err));
        }
    }, [slug]);

    useEffect(() => void loadMe(), [loadMe]);
    useEffect(() => void loadInbox(), [loadInbox]);
    useEffect(() => {
        const echo = connect(info.realtime);
        setLive(echo);
        return () => echo.disconnect();
    }, [info.realtime]);
    const userId = me?.user.id;
    useEffect(() => {
        if (!live || !userId) return;
        const refresh = () => {
            void loadInbox();
            void loadMe();
        };
        // Also on every reconnection, for what arrived while it was down.
        live.private(`users.${userId}`).subscribed(refresh).listen('InboxChanged', refresh);
        return () => live.leave(`users.${userId}`);
    }, [live, userId, loadInbox, loadMe]);
    useEffect(() => {
        if (!live || !slug) return;
        // Being in this channel is what shows the person as online.
        live.join(`workspaces.${slug}`).listen('MemberChanged', () => void loadInbox());
        return () => live.leave(`workspaces.${slug}`);
    }, [live, slug, loadInbox]);

    const open = inbox?.conversations.find((c) => c.id === openId);
    return (
        <div className="flex h-dvh">
            <aside
                className={cn('flex w-full shrink-0 flex-col border-r bg-sidebar md:w-72', open && 'hidden md:flex')}
            >
                <header className="flex h-14 items-center gap-2 border-b px-3">
                    {me && me.workspaces.length > 1 ? (
                        <select
                            aria-label="Workspace"
                            className="min-w-0 flex-1 bg-transparent font-semibold outline-none focus-visible:ring-2 focus-visible:ring-ring"
                            value={slug}
                            onChange={(e) => {
                                setSlug(e.target.value);
                                setInbox(undefined);
                                setOpenId(undefined);
                            }}
                        >
                            {me.workspaces.map((ws) => (
                                <option key={ws.slug} value={ws.slug}>
                                    {ws.unread ? `${ws.name} (${ws.unread})` : ws.name}
                                </option>
                            ))}
                        </select>
                    ) : (
                        <h1 className="min-w-0 flex-1 truncate font-semibold">
                            {me?.workspaces[0]?.name ?? info.name}
                        </h1>
                    )}
                    <Button variant="ghost" size="icon" aria-label="Sair" title="Sair" onClick={onLogout}>
                        <LogOut />
                    </Button>
                </header>
                {error && (
                    <p role="alert" className="border-b px-3 py-2 text-sm text-destructive">
                        {error}
                    </p>
                )}
                <nav aria-label="Conversas" className="min-h-0 flex-1 space-y-4 overflow-y-auto p-2">
                    {me && !me.workspaces.length && (
                        <p className="p-2 text-muted-foreground">Você ainda não participa de nenhum workspace.</p>
                    )}
                    <Group
                        title="Canais"
                        list={inbox?.conversations.filter((c) => c.kind === 'canal')}
                        {...{ openId, setOpenId }}
                    />
                    <Group
                        title="Mensagens diretas"
                        list={inbox?.conversations.filter((c) => c.kind !== 'canal')}
                        {...{ openId, setOpenId }}
                    />
                </nav>
            </aside>
            {open && slug && me ? (
                <Room
                    key={open.id}
                    slug={slug}
                    conversation={open}
                    people={new Map(inbox?.people.map((p) => [p.id, p.name]))}
                    live={live}
                    onBack={() => setOpenId(undefined)}
                    onRead={loadInbox}
                />
            ) : (
                <p className="hidden flex-1 items-center justify-center text-muted-foreground md:flex">
                    Escolha uma conversa.
                </p>
            )}
        </div>
    );
}

function Group({
    title,
    list,
    openId,
    setOpenId,
}: {
    title: string;
    list?: Conversation[];
    openId?: string;
    setOpenId: (id: string) => void;
}) {
    if (!list?.length) return null;
    return (
        <section>
            <h2 className="px-2 pb-1 text-xs font-medium text-muted-foreground">{title}</h2>
            <ul>
                {list.map((c) => (
                    <li key={c.id}>
                        <button
                            type="button"
                            aria-current={c.id === openId}
                            className={cn(
                                'flex min-h-10 w-full items-center gap-2 rounded-md px-2 text-left outline-none hover:bg-sidebar-accent focus-visible:ring-2 focus-visible:ring-ring aria-[current=true]:bg-sidebar-accent',
                                c.unread > 0 && 'font-semibold',
                            )}
                            onClick={() => setOpenId(c.id)}
                        >
                            {c.kind === 'canal' &&
                                (c.private ? (
                                    <Lock className="size-4 shrink-0" />
                                ) : (
                                    <Hash className="size-4 shrink-0" />
                                ))}
                            <span className="min-w-0 flex-1 truncate">{c.name}</span>
                            {c.unread > 0 && (
                                <span
                                    aria-label={`${c.unread} não lidas`}
                                    className="rounded-full bg-primary px-1.5 text-xs text-primary-foreground"
                                >
                                    {c.unread}
                                </span>
                            )}
                        </button>
                    </li>
                ))}
            </ul>
        </section>
    );
}

function Room({
    slug,
    conversation: conv,
    people,
    live,
    onBack,
    onRead,
}: {
    slug: string;
    conversation: Conversation;
    people: Map<string, string>;
    live?: Live;
    onBack: () => void;
    onRead: () => void;
}) {
    const [page, setPage] = useState<Messages>();
    const [error, setError] = useState<string>();
    const from = useRef('0');
    const latest = useRef(0);
    const log = useRef<HTMLDivElement>(null);
    // Distance to the end, kept while older messages come in above.
    const bottom = useRef(0);

    const load = useCallback(async () => {
        const turn = ++latest.current;
        try {
            const next = await Server.messages(slug, conv.id, from.current);
            if (turn !== latest.current) return;
            setPage(next);
            setError(undefined);
            await Server.markRead(slug, conv.id);
            onRead();
        } catch (err) {
            if (turn === latest.current) setError(reason(err));
        }
    }, [slug, conv.id, onRead]);

    useEffect(() => void load(), [load]);
    useEffect(() => {
        if (!live) return;
        live.private(`conversations.${conv.id}`)
            .subscribed(() => void load())
            .listen('ConversationChanged', () => void load());
        return () => live.leave(`conversations.${conv.id}`);
    }, [live, conv.id, load]);
    useLayoutEffect(() => {
        const el = log.current;
        if (el) el.scrollTop = el.scrollHeight - el.clientHeight - bottom.current;
    }, [page]);

    const roots = page?.messages.filter((m) => !m.parentId) ?? [];
    const replies = (id: string) => page?.messages.filter((m) => m.parentId === id).length ?? 0;
    return (
        <main className="flex min-w-0 flex-1 flex-col">
            <header className="flex h-14 items-center gap-2 border-b px-3">
                <Button variant="ghost" size="icon-lg" className="md:hidden" aria-label="Voltar" onClick={onBack}>
                    <ArrowLeft />
                </Button>
                <h1 className="truncate font-semibold">{conv.kind === 'canal' ? `#${conv.name}` : conv.name}</h1>
                {conv.topic && <p className="min-w-0 truncate text-sm text-muted-foreground">{conv.topic}</p>}
            </header>
            <div
                ref={log}
                role="log"
                aria-label="Mensagens"
                className="min-h-0 flex-1 overflow-y-auto py-3"
                onScroll={(e) => {
                    const el = e.currentTarget;
                    const left = el.scrollHeight - el.clientHeight - el.scrollTop;
                    bottom.current = left < 40 ? 0 : left;
                }}
            >
                {page && page.older !== '0' && (
                    <div className="pb-3 text-center">
                        <Button
                            variant="outline"
                            onClick={() => {
                                from.current = page.older;
                                void load();
                            }}
                        >
                            Carregar anteriores
                        </Button>
                    </div>
                )}
                {page && !roots.length && <p className="px-4 text-muted-foreground">Nenhuma mensagem ainda.</p>}
                {roots.map((m, i) => (
                    <Item
                        key={m.id}
                        m={m}
                        before={roots[i - 1]}
                        author={people.get(m.userId)}
                        replies={replies(m.id)}
                    />
                ))}
            </div>
            {error && (
                <p role="alert" className="flex items-center gap-3 border-t px-4 py-2 text-sm text-destructive">
                    <span className="flex-1">{error}</span>
                    <Button variant="outline" size="sm" onClick={() => void load()}>
                        Tentar de novo
                    </Button>
                </p>
            )}
            {!conv.archived && (
                <Composer
                    placeholder={`Mensagem em ${conv.kind === 'canal' ? `#${conv.name}` : conv.name}`}
                    onSend={async (text, id) => {
                        await Server.send(slug, conv.id, text, id);
                        bottom.current = 0;
                        void load();
                    }}
                />
            )}
        </main>
    );
}

function Item({ m, before, author, replies }: { m: Message; before?: Message; author?: string; replies: number }) {
    const sent = new Date(m.ts);
    const newDay = !before || day.format(new Date(before.ts)) !== day.format(sent);
    const follows = !newDay && before.userId === m.userId && +sent - +new Date(before.ts) < 5 * 60_000;
    return (
        <>
            {newDay && <p className="px-4 pt-4 pb-1 text-center text-xs text-muted-foreground">{day.format(sent)}</p>}
            <article className={cn('px-4', follows ? 'pt-0.5' : 'pt-3')}>
                {!follows && (
                    <p className="flex items-baseline gap-2">
                        <span className="font-semibold">{author ?? 'Pessoa removida'}</span>
                        <time dateTime={m.ts} className="text-xs text-muted-foreground">
                            {time.format(sent)}
                        </time>
                    </p>
                )}
                {m.text && <p className="break-words whitespace-pre-wrap">{m.text}</p>}
                {m.attachments.map((a) => (
                    <p key={a.id} className="flex items-center gap-1.5 text-sm text-muted-foreground">
                        <Paperclip className="size-4 shrink-0" aria-label="Anexo" />
                        <span className="truncate">{a.name}</span>
                    </p>
                ))}
                {(m.edited || replies > 0) && (
                    <p className="text-xs text-muted-foreground">
                        {[replies && (replies === 1 ? '1 resposta' : `${replies} respostas`), m.edited && 'editada']
                            .filter(Boolean)
                            .join(', ')}
                    </p>
                )}
            </article>
        </>
    );
}

function Composer({
    placeholder,
    onSend,
}: {
    placeholder: string;
    onSend: (text: string, id: string) => Promise<void>;
}) {
    const [text, setText] = useState('');
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState<string>();
    // The same text keeps its id until it goes through, so a retry never posts twice.
    const attempt = useRef({ text: '', id: '' });
    const field = useRef<HTMLTextAreaElement>(null);
    const send = async () => {
        const body = text.trim();
        if (!body || busy) return;
        if (attempt.current.text !== body) attempt.current = { text: body, id: crypto.randomUUID() };
        setBusy(true);
        setError(undefined);
        try {
            await onSend(body, attempt.current.id);
            attempt.current = { text: '', id: '' };
            setText((now) => (now.trim() === body ? '' : now));
        } catch (err) {
            setError(reason(err));
        } finally {
            setBusy(false);
            field.current?.focus();
        }
    };
    return (
        <form
            className="border-t p-3"
            onSubmit={(e) => {
                e.preventDefault();
                void send();
            }}
        >
            {error && (
                <p role="alert" className="pb-2 text-sm text-destructive">
                    {error}
                </p>
            )}
            <div className="flex items-end gap-2">
                <Textarea
                    ref={field}
                    rows={1}
                    className="max-h-40 min-h-10 flex-1 resize-none"
                    aria-label={placeholder}
                    placeholder={placeholder}
                    maxLength={4000}
                    value={text}
                    onChange={(e) => setText(e.target.value)}
                    onKeyDown={(e) => {
                        // On a phone Enter breaks the line, as its keyboard has no Shift+Enter.
                        if (e.key !== 'Enter' || e.shiftKey || e.nativeEvent.isComposing) return;
                        if (matchMedia('(pointer: coarse)').matches) return;
                        e.preventDefault();
                        void send();
                    }}
                />
                <Button
                    type="submit"
                    className="size-10"
                    size="icon"
                    aria-label="Enviar"
                    disabled={busy || !text.trim()}
                >
                    <SendHorizontal />
                </Button>
            </div>
        </form>
    );
}

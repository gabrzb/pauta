import { useCallback, useEffect, useRef, useState } from 'react';
import { ArrowLeft, Hash, Lock, LogOut } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import { Composer } from './composer';
import { reason } from './form';
import { LoadError, useStickToEnd } from './log';
import { Item, type Place } from './message';
import { Server, type Conversation, type Inbox, type Info, type Me, type Messages } from './mygo';
import { connect, type Live } from './realtime';
import { Thread } from './thread';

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
                    {inbox && !inbox.conversations.length && (
                        <p className="p-2 text-muted-foreground">
                            Você ainda não está em nenhuma conversa. Peça ao seu responsável para incluir você.
                        </p>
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
                    me={me.user.id}
                    can={inbox!.can}
                    onBack={() => setOpenId(undefined)}
                    onRead={loadInbox}
                />
            ) : (
                <p className="hidden flex-1 items-center justify-center text-muted-foreground md:flex">
                    {!!inbox?.conversations.length && 'Escolha uma conversa.'}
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
    me,
    can,
    onBack,
    onRead,
}: {
    slug: string;
    conversation: Conversation;
    people: Map<string, string>;
    live?: Live;
    me: string;
    can: Record<string, boolean>;
    onBack: () => void;
    onRead: () => void;
}) {
    const [page, setPage] = useState<Messages>();
    const [error, setError] = useState<string>();
    const from = useRef('0');
    const latest = useRef(0);
    const [threadId, setThreadId] = useState<string>();
    const { log, toEnd } = useStickToEnd(page, !!threadId);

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

    const roots = page?.messages.filter((m) => !m.parentId) ?? [];
    const replies = (id: string) => page?.messages.filter((m) => m.parentId === id) ?? [];
    const thread = roots.find((m) => m.id === threadId);
    const place: Place = { slug, me, people, can, archived: conv.archived, onChange: () => void load() };
    const send = async (parent: string, text: string, id: string, files: number[]) => {
        await Server.send(slug, conv.id, parent, text, id, files);
        void load();
    };
    return (
        <>
            <main className={cn('flex min-w-0 flex-1 flex-col', thread && 'max-md:hidden')}>
                <header className="flex h-14 items-center gap-2 border-b px-3">
                    <Button variant="ghost" size="icon-lg" className="md:hidden" aria-label="Voltar" onClick={onBack}>
                        <ArrowLeft />
                    </Button>
                    <h1 className="truncate font-semibold">{conv.kind === 'canal' ? `#${conv.name}` : conv.name}</h1>
                    {conv.topic && (
                        <p className="min-w-0 truncate text-sm text-muted-foreground max-md:hidden">{conv.topic}</p>
                    )}
                </header>
                <div {...log} role="log" aria-label="Mensagens" className="min-h-0 flex-1 overflow-y-auto py-3">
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
                            place={place}
                            m={m}
                            before={roots[i - 1]}
                            replies={replies(m.id).length}
                            onThread={() => setThreadId(m.id)}
                        />
                    ))}
                </div>
                {error && <LoadError error={error} onRetry={() => void load()} />}
                {!conv.archived && (
                    <Composer
                        slug={slug}
                        conversation={conv.id}
                        canAttach={!!can.attachments}
                        placeholder={`Mensagem em ${conv.kind === 'canal' ? `#${conv.name}` : conv.name}`}
                        onSend={async (...message) => {
                            await send('', ...message);
                            toEnd();
                        }}
                    />
                )}
            </main>
            {thread && (
                <Thread
                    key={thread.id}
                    place={place}
                    conversation={conv.id}
                    root={thread}
                    replies={replies(thread.id)}
                    error={error}
                    onRetry={() => void load()}
                    onSend={(...message) => send(thread.id, ...message)}
                    onClose={() => setThreadId(undefined)}
                />
            )}
        </>
    );
}

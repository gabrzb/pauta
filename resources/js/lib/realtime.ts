import { router } from '@inertiajs/react';
import { echo, echoIsConfigured } from '@laravel/echo-react';
import { useSyncExternalStore } from 'react';
import type { Message } from '@/types';

/** A tiny store React reads with useSyncExternalStore. */
function store<T>(initial: T) {
    let value = initial;
    const listeners = new Set<() => void>();
    return {
        get: () => value,
        set: (next: T) => {
            value = next;
            listeners.forEach((l) => l());
        },
        subscribe: (l: () => void) => (listeners.add(l), () => void listeners.delete(l)),
    };
}

interface Outgoing {
    ws: string;
    msg: Message;
    url: string;
    body: Record<string, unknown>;
}

/**
 * Messages on their way to the server: "fila" while offline, "erro" when the send failed.
 * The server dedupes by client_id, so sending one again never doubles it.
 */
const outbox = store<Outgoing[]>([]);
const setStatus = (id: string, status: Message['status']) =>
    outbox.set(outbox.get().map((o) => (o.msg.id === id ? { ...o, msg: { ...o.msg, status } } : o)));
const drop = (id: string) => outbox.set(outbox.get().filter((o) => o.msg.id !== id));

function deliver(o: Outgoing) {
    if (!navigator.onLine) return setStatus(o.msg.id, 'fila');
    setStatus(o.msg.id, undefined);
    router.post(o.url, o.body as never, {
        preserveScroll: true,
        preserveState: true,
        async: true,
        onSuccess: () => drop(o.msg.id),
        onError: () => setStatus(o.msg.id, 'erro'),
        onHttpException: () => setStatus(o.msg.id, 'erro'),
        onNetworkError: () => {
            setStatus(o.msg.id, navigator.onLine ? 'erro' : 'fila');
            return false;
        },
    });
}

/** Shows msg at once and sends it, now or when the connection comes back. */
export function enqueue(ws: string, msg: Message, url: string, body: Record<string, unknown>) {
    const o = { ws, msg, url, body };
    outbox.set([...outbox.get(), o]);
    deliver(o);
}

export function resend(id: string) {
    const o = outbox.get().find((x) => x.msg.id === id);
    if (o) deliver(o);
}

addEventListener('online', () =>
    outbox
        .get()
        .filter((o) => o.msg.status === 'fila')
        .forEach(deliver),
);

export const useOutbox = () => useSyncExternalStore(outbox.subscribe, outbox.get);

/** Who is online in the workspace, from its presence channel; null while there's no connection. */
export const online = store<Set<string> | null>(null);
export const useOnlineIds = () => useSyncExternalStore(online.subscribe, online.get);

/** Who is typing in each conversation (person id → name), until 4 s pass without news. */
const typists = store<Record<string, Record<string, string>>>({});
const typingTimers = new Map<string, ReturnType<typeof setTimeout>>();

export function typing(convId: string, id: string, name: string) {
    const set = (names: Record<string, string>) => typists.set({ ...typists.get(), [convId]: names });
    set({ ...typists.get()[convId], [id]: name });
    const key = `${convId}:${id}`;
    clearTimeout(typingTimers.get(key));
    typingTimers.set(
        key,
        setTimeout(() => {
            const { [id]: _, ...rest } = typists.get()[convId] ?? {};
            set(rest);
        }, 4000),
    );
}

export const useTypists = (convId: string) =>
    Object.values(useSyncExternalStore(typists.subscribe, typists.get)[convId] ?? {});

const lastWhisper = new Map<string, number>();

/** Tells the conversation's other open tabs the person is typing, at most every 3 s. */
export function whisperTyping(convId: string, me: { id: string; name: string }) {
    if (!echoIsConfigured() || !convId || Date.now() - (lastWhisper.get(convId) ?? 0) < 3000) return;
    lastWhisper.set(convId, Date.now());
    echo().private(`conversations.${convId}`).whisper('typing', { id: me.id, name: me.name });
}

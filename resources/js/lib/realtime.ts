import { router } from '@inertiajs/react';
import { echo, echoIsConfigured } from '@laravel/echo-react';
import { useSyncExternalStore } from 'react';
import type { Message } from '@/types';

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
 * Messages on their way to the server: "queued" while offline, "failed" when the send failed.
 * The server dedupes by client_id, so sending one again never doubles it.
 */
const outbox = store<Outgoing[]>([]);
const setStatus = (id: string, status: Message['status']) =>
    outbox.set(outbox.get().map((o) => (o.msg.id === id ? { ...o, msg: { ...o.msg, status } } : o)));
const drop = (id: string) => outbox.set(outbox.get().filter((o) => o.msg.id !== id));

function deliver(o: Outgoing) {
    if (!navigator.onLine) return setStatus(o.msg.id, 'queued');
    setStatus(o.msg.id, undefined);
    router.post(o.url, o.body as never, {
        preserveScroll: true,
        preserveState: true,
        async: true,
        // A full answer comes without these and would empty the picker or the inbox if one is open.
        except: ['findable', 'mentions'],
        onSuccess: () => drop(o.msg.id),
        onError: () => setStatus(o.msg.id, 'failed'),
        onHttpException: () => setStatus(o.msg.id, 'failed'),
        onNetworkError: () => {
            setStatus(o.msg.id, navigator.onLine ? 'failed' : 'queued');
            return false;
        },
    });
}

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
        .filter((o) => o.msg.status === 'queued')
        .forEach(deliver),
);

export const useOutbox = () => useSyncExternalStore(outbox.subscribe, outbox.get);

export const online = store<Set<string> | null>(null);
export const useOnlineIds = () => useSyncExternalStore(online.subscribe, online.get);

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

export function whisperTyping(convId: string, me: { id: string; name: string }) {
    if (!echoIsConfigured() || !convId || Date.now() - (lastWhisper.get(convId) ?? 0) < 3000) return;
    lastWhisper.set(convId, Date.now());
    echo().private(`conversations.${convId}`).whisper('typing', { id: me.id, name: me.name });
}

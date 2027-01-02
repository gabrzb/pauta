import type { VisitOptions } from '@inertiajs/core';
import { router } from '@inertiajs/react';
import { echo, echoIsConfigured } from '@laravel/echo-react';
import { useSyncExternalStore } from 'react';
import { toast } from 'sonner';
import type { Message } from '@/types';
import { t } from '@/lang';

export function store<T>(initial: T) {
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
export const discard = (id: string) => outbox.set(outbox.get().filter((o) => o.msg.id !== id));

/** Says why the server refused, and keeps the page with what was typed. */
export const refused: Pick<VisitOptions, 'onError' | 'onHttpException'> = {
    onError: (errors) => void toast.error(Object.values(errors)[0]),
    onHttpException: ({ status, data }) => {
        const page = data as { props?: { error?: { message: string } } };
        toast.error((status === 403 && page.props?.error?.message) || t.chat.notSent);
        return false;
    },
};

let sending = false;

/** One at a time, so the server keeps them in the order they were written. */
function deliver() {
    const o = outbox.get().find((x) => x.msg.status !== 'failed');
    if (sending || !o) return;
    if (!navigator.onLine) {
        const waiting = (x: Outgoing) => (x.msg.status ? x : { ...x, msg: { ...x.msg, status: 'queued' as const } });
        return outbox.set(outbox.get().map(waiting));
    }
    const { id } = o.msg;
    const { pathname } = location;
    sending = true;
    setStatus(id, undefined);
    router.post(o.url, o.body as never, {
        preserveScroll: true,
        preserveState: true,
        async: true,
        // A full answer comes without these and would empty the picker or the inbox if one is open.
        except: ['findable', 'mentions', 'members', 'otherChannels', 'groupHandles', 'saved', 'pinned'],
        // After a page change, Inertia calls a refusal a success: it stays in the outbox and goes again.
        onSuccess: () => location.pathname === pathname && discard(id),
        onError: (errors) => {
            setStatus(id, 'failed');
            refused.onError?.(errors);
        },
        onHttpException: (response) => {
            setStatus(id, 'failed');
            return refused.onHttpException?.(response);
        },
        onNetworkError: () => {
            setStatus(id, navigator.onLine ? 'failed' : 'queued');
            return false;
        },
        onFinish: () => {
            sending = false;
            deliver();
        },
    });
}

export function enqueue(ws: string, msg: Message, url: string, body: Record<string, unknown>) {
    outbox.set([...outbox.get(), { ws, msg, url, body }]);
    deliver();
}

export function resend(id: string) {
    setStatus(id, undefined);
    deliver();
}

addEventListener('online', deliver);

export const useOutbox = () => useSyncExternalStore(outbox.subscribe, outbox.get);

/** What the server reads together for the list of messages. */
export const MESSAGE_PROPS = ['messages', 'older', 'newer', 'olderReplies', 'newerReplies'];

const stale = new Set<string>();
let refreshing = false;

/** One reload at a time, and none while the tab is hidden: a reload reads the open conversation. */
export function refresh(...props: string[]) {
    props.forEach((prop) => stale.add(prop));
    if (refreshing || document.hidden || !stale.size) return;
    const only = [...stale];
    stale.clear();
    refreshing = true;
    router.reload({
        only,
        onFinish: () => {
            refreshing = false;
            refresh();
        },
    });
}

document.addEventListener('visibilitychange', () => refresh());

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

import { router } from '@inertiajs/react';
import { useEcho, useEchoPresence } from '@laravel/echo-react';
import { useEffect } from 'react';
import { toast } from 'sonner';
import { online, typing } from '@/lib/realtime';
import { useWorkspace } from '@/lib/workspace';

interface Inbox {
    conversationId: string;
    mentioned: string[];
    joined?: boolean;
    /** The slug; only a new message carries it. */
    workspace?: string;
}

interface Member {
    id: string;
    name: string;
}

/** The open conversation's live updates: messages from others, and who is typing. */
function OpenConversation({ id, me }: { id: string; me: string }) {
    const reload = () =>
        router.reload({ only: ['messages', 'older', 'newer', 'pinned', 'dms', 'files', 'newMentions'] });
    const { channel } = useEcho(`conversations.${id}`, 'ConversationChanged', reload);

    useEffect(() => {
        let first = true;
        channel()
            // Back from a dropped connection, catch up on what was said meanwhile.
            ?.subscribed(() => (first ? (first = false) : reload()))
            .listenForWhisper('typing', (e: Member) => e.id !== me && typing(id, e.id, e.name));
    }, [channel, id, me]);

    return null;
}

/** Whether the clock (HH:MM) is in the quiet hours; a window like 20:00–08:00 crosses midnight. */
export const quiet = (clock: string, from: string, to: string) =>
    from !== to && (from < to ? clock >= from && clock < to : clock >= from || clock < to);

/** A short tone, the mention sound. */
function beep() {
    const audio = new AudioContext();
    const tone = audio.createOscillator();
    const gain = audio.createGain();
    tone.frequency.value = 880;
    gain.gain.setValueAtTime(0.15, audio.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.001, audio.currentTime + 0.25);
    tone.connect(gain).connect(audio.destination);
    tone.start();
    tone.stop(audio.currentTime + 0.25);
    tone.onended = () => void audio.close();
}

/** Subscribes the shell to its channels. Only rendered when Reverb is configured. */
export function Realtime() {
    const s = useWorkspace();
    const openId = s.url.split('?')[0].match(/\/c\/(\d+)/)?.[1];

    useEcho<Inbox>(
        `users.${s.me.id}`,
        'InboxChanged',
        (e) => {
            if (e.conversationId !== openId)
                router.reload({
                    only: ['conversations', 'otherChannels', 'members', 'workspaces', 'dms', 'newMentions', 'items'],
                });
            if (e.joined) return void toast('Adicionaram você a um canal');
            const c = s.conv(e.conversationId);
            const where = c
                ? c.kind === 'canal'
                    ? `#${c.name}`
                    : c.name
                : (s.workspaces.find((w) => w.id === e.workspace)?.name ?? '');
            const mentioned = e.mentioned.includes(s.me.id);
            if (mentioned) toast(where ? `Nova menção em ${where}` : 'Nova menção');

            const p = s.prefs;
            const clock = new Date().toTimeString().slice(0, 5);
            const wanted = p.notify === 'tudo' || (p.notify === 'mencoes' && (mentioned || c?.kind !== 'canal'));
            if (!wanted || c?.muted || quiet(clock, p.quietFrom, p.quietTo)) return;
            if (mentioned && p.sound) beep();
            if (!document.hidden || !('Notification' in window) || Notification.permission !== 'granted') return;
            const n = new Notification(
                mentioned ? `Nova menção${where && ` em ${where}`}` : `Nova mensagem${where && ` em ${where}`}`,
                {
                    tag: e.conversationId,
                },
            );
            n.onclick = () => {
                focus();
                router.visit(`/w/${e.workspace ?? s.ws}/c/${e.conversationId}`);
            };
        },
        [s.me.id, s.ws, openId, s.conv, s.prefs, s.workspaces],
    );
    // The server ended the session already: a reload lands on the login.
    useEcho(`users.${s.me.id}`, 'AccessRevoked', () => location.reload(), [s.me.id]);

    const presence = useEchoPresence(
        `workspaces.${s.ws}`,
        'MemberChanged',
        () => router.reload({ only: ['members'] }),
        [s.ws],
    );
    useEffect(() => {
        const ids = () => online.get() ?? new Set<string>();
        presence
            .channel()
            ?.here((all: Member[]) => online.set(new Set(all.map((m) => m.id))))
            .joining((m: Member) => online.set(new Set(ids()).add(m.id)))
            .leaving((m: Member) => {
                const next = new Set(ids());
                next.delete(m.id);
                online.set(next);
            });
        return () => online.set(null);
    }, [presence.channel]);

    return openId ? <OpenConversation key={openId} id={openId} me={s.me.id} /> : null;
}

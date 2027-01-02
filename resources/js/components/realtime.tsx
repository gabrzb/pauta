import { router } from '@inertiajs/react';
import { useEcho, useEchoPresence } from '@laravel/echo-react';
import { useEffect } from 'react';
import { toast } from 'sonner';
import { MESSAGE_PROPS, online, refresh, typing } from '@/lib/realtime';
import { useWorkspace } from '@/lib/workspace';
import { t } from '@/lang';

interface Inbox {
    conversationId: string;
    mentioned: string[];
    direct?: boolean;
    muted?: boolean;
    joined?: boolean;
    opened?: boolean;
    workspace?: string;
}

const ALSO_CHANGED = {
    sent: ['files', 'dms', 'newMentions'],
    edited: ['pinned', 'dms', 'newMentions'],
    deleted: ['pinned', 'files', 'dms', 'newMentions'],
    reacted: [],
    pinned: ['pinned'],
};

const refreshConversation = ({ what }: { what: keyof typeof ALSO_CHANGED }) =>
    refresh(...MESSAGE_PROPS, ...ALSO_CHANGED[what]);

const refreshSidebar = () => refresh('conversations', 'workspaces', 'dms', 'newMentions', 'items');
const refreshPeople = () => refresh('members', 'otherChannels');

function onReconnect(run: () => void) {
    let first = true;
    return () => (first ? void (first = false) : run());
}

function OpenConversation({ id, me }: { id: string; me: string }) {
    const { channel } = useEcho(`conversations.${id}`, 'ConversationChanged', refreshConversation);

    useEffect(() => {
        channel()
            ?.subscribed(onReconnect(() => refreshConversation({ what: 'deleted' })))
            .listenForWhisper('typing', (e: { id: string; name: string }) => e.id !== me && typing(id, e.id, e.name));
    }, [channel, id, me]);

    return null;
}

export const quiet = (clock: string, from: string, to: string) =>
    from !== to && (from < to ? clock >= from && clock < to : clock >= from || clock < to);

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

export function Realtime() {
    const s = useWorkspace();
    const openId = s.openId;

    useEcho<Inbox>(
        `users.${s.me.id}`,
        'InboxChanged',
        (e) => {
            if (e.conversationId !== openId) refreshSidebar();
            const c = s.conv(e.conversationId);
            if (e.joined || !c) refreshPeople();
            if (e.opened) return;
            if (e.joined) return void toast(t.chat.addedYou);
            const where = c
                ? c.kind === 'channel'
                    ? `#${c.name}`
                    : c.name
                : (s.workspaces.find((w) => w.id === e.workspace)?.name ?? '');
            const mentioned = e.mentioned.includes(s.me.id);
            if (mentioned) toast(t.chat.newMention(where));

            const p = s.prefs;
            const clock = new Date().toTimeString().slice(0, 5);
            const wanted = p.notify === 'all' || (p.notify === 'mentions' && (mentioned || e.direct));
            if (!wanted || e.muted || quiet(clock, p.quietFrom, p.quietTo)) return;
            if (mentioned && p.sound) beep();
            if (!document.hidden || !('Notification' in window) || Notification.permission !== 'granted') return;
            const n = new Notification(mentioned ? t.chat.newMention(where) : t.chat.newMessage(where), {
                tag: e.conversationId,
            });
            n.onclick = () => {
                focus();
                router.visit(`/w/${e.workspace ?? s.ws}/c/${e.conversationId}`);
            };
        },
        [s.me.id, s.ws, openId, s.conv, s.prefs, s.workspaces],
    );
    const { channel } = useEcho(`users.${s.me.id}`, 'AccessRevoked', () => location.reload(), [s.me.id]);
    useEffect(
        () =>
            void channel()?.subscribed(
                onReconnect(() => {
                    refreshSidebar();
                    refreshPeople();
                }),
            ),
        [channel],
    );

    const presence = useEchoPresence(`workspaces.${s.ws}`, 'MemberChanged', () => refresh('members'), [s.ws]);
    useEffect(() => {
        const ids = () => online.get() ?? new Set<string>();
        presence
            .channel()
            ?.here((all: { id: string }[]) => online.set(new Set(all.map((m) => m.id))))
            .joining((m: { id: string }) => online.set(new Set(ids()).add(m.id)))
            .leaving((m: { id: string }) => {
                const next = new Set(ids());
                next.delete(m.id);
                online.set(next);
            });
        return () => online.set(null);
    }, [presence.channel]);

    return openId ? <OpenConversation key={openId} id={openId} me={s.me.id} /> : null;
}

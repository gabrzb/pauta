import { router } from '@inertiajs/react';
import { useEcho, useEchoPresence } from '@laravel/echo-react';
import { useEffect } from 'react';
import { toast } from 'sonner';
import { online, typing } from '@/lib/realtime';
import { useWorkspace } from '@/lib/workspace';

interface Inbox {
    conversationId: string;
    mentioned: string[];
}

interface Member {
    id: string;
    name: string;
}

/** The open conversation's live updates: messages from others, and who is typing. */
function OpenConversation({ id, me }: { id: string; me: string }) {
    const reload = () => router.reload({ only: ['messages', 'older', 'pinned'] });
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

/** Subscribes the shell to its channels. Only rendered when Reverb is configured. */
export function Realtime() {
    const s = useWorkspace();
    const openId = s.url.split('?')[0].match(/\/c\/(\d+)/)?.[1];

    useEcho<Inbox>(
        `users.${s.me.id}`,
        'InboxChanged',
        (e) => {
            if (e.mentioned.includes(s.me.id)) {
                const c = s.conv(e.conversationId);
                toast(c ? `Nova menção em ${c.kind === 'canal' ? `#${c.name}` : c.name}` : 'Nova menção');
            }
            if (e.conversationId !== openId) router.reload({ only: ['conversations', 'otherChannels', 'members'] });
        },
        [s.me.id, openId, s.conv],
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

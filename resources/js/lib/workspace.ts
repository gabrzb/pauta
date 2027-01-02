import { router, usePage } from '@inertiajs/react';
import { createContext, useContext } from 'react';
import { discard, enqueue, MESSAGE_PROPS, refused, resend, useOnlineIds, useOutbox } from '@/lib/realtime';
import type {
    Attachment,
    AuthUser,
    Conversation,
    Message,
    PermKey,
    Prefs,
    Role,
    User,
    WorkspaceProps,
    Workspace,
} from '@/types';
import { t } from '@/lang';

export const ROLE_LABELS: Record<Role, string> = {
    owner: t.common.roles.owner,
    admin: t.common.roles.admin,
    member: t.common.roles.member,
    guest: t.common.roles.guest,
    messages_only: t.common.roles.messages_only,
};

export const DEFAULT_PREFS: Prefs = {
    theme: 'system',
    density: 'compact',
    notify: 'mentions',
    sound: true,
    email: false,
    quietFrom: '20:00',
    quietTo: '08:00',
    enterSends: true,
};

export const initials = (name: string) =>
    name
        .split(' ')
        .map((w) => w[0])
        .slice(0, 2)
        .join('')
        .toUpperCase();

const fromAuthUser = (u: AuthUser | null): User => ({
    id: String(u?.id ?? ''),
    name: u?.name ?? '',
    initials: initials(u?.name ?? ''),
    title: '',
    email: u?.email ?? '',
    presence: 'online',
    lastSeen: t.common.now,
});

const removedUser = (id: string): User => ({
    id,
    name: t.common.removedPerson,
    initials: '?',
    title: '',
    email: '',
    presence: 'offline',
    lastSeen: '',
});

const conversationIn = (url: string) => url.match(/\/c\/(\d+)/)?.[1];

export const convLabel = (c: Pick<Conversation, 'kind' | 'name'>) => (c.kind === 'channel' ? `#${c.name}` : c.name);

export const isChannelName = (name: string) => /^[a-z0-9-]{2,40}$/.test(name);

export const asUser = (p: { user_id: number; name: string; email: string; title?: string }): User => ({
    id: String(p.user_id),
    name: p.name,
    initials: initials(p.name),
    title: p.title ?? '',
    email: p.email,
    presence: 'offline',
    lastSeen: '',
});

function build(
    props: ReturnType<typeof usePage<WorkspaceProps>>['props'],
    url: string,
    onlineIds: ReturnType<typeof useOnlineIds>,
    outbox: ReturnType<typeof useOutbox>,
) {
    const ws = url.match(/^\/w\/([^/?#]+)/)?.[1] ?? '';
    const members = (props.members ?? []).map((u) => ({
        ...u,
        presence: onlineIds?.has(u.id) ? ('online' as const) : u.presence,
        lastSeen: seenAgo(u.lastSeenAt),
    }));
    // The answer brings the sent message a moment before the outbox lets go of it.
    const arrived = new Set((props.messages ?? []).map((m) => `local:${m.clientId}`));
    const outgoing = outbox.filter((o) => o.ws === ws && !arrived.has(o.msg.id)).map((o) => o.msg);
    const byId = new Map(members.map((u) => [u.id, u]));
    const self = fromAuthUser(props.auth.user);
    const me = props.me ?? {
        ...self,
        ...byId.get(self.id),
        presence: 'online' as const,
        role: props.role,
    };
    const convs = props.conversations ?? [];
    const others = props.otherChannels ?? [];
    const all = [...convs, ...others];

    return {
        ws,
        url,
        workspace: props.workspace ?? {
            id: ws,
            name: ws,
            initials: ws.slice(0, 2).toUpperCase(),
            unread: 0,
            domain: '',
        },
        workspaces: props.workspaces ?? [],
        me,
        members,
        convs,
        others,
        messages: [...(props.messages ?? []), ...outgoing],
        drafts: props.drafts ?? {},
        saved: props.saved ?? [],
        groupHandles: props.groupHandles ?? [],
        prefs: props.prefs ?? DEFAULT_PREFS,
        isAdmin: me.role === 'owner' || me.role === 'admin',
        isRestricted: me.role === 'messages_only',
        can: (k: PermKey) => props.can?.[k] ?? false,
        user: (id: string) => byId.get(id) ?? removedUser(id),
        conv: (id: string): Conversation | undefined => all.find((c) => c.id === id),
        openId: conversationIn(url),
        unreadDms: (props.workspaces ?? []).reduce((n, w) => n + (w.unreadDms ?? 0), 0),
        unread: (convId: string) => all.find((c) => c.id === convId)?.unread ?? 0,
    };
}

let built: { from: Parameters<typeof build>; workspace: ReturnType<typeof build> } | undefined;

/** Built once for each change, and shared by every row on the screen. */
export function useWorkspace() {
    const { props, url } = usePage<WorkspaceProps>();
    const from: Parameters<typeof build> = [props, url, useOnlineIds(), useOutbox()];
    if (!built || from.some((part, i) => part !== built!.from[i])) built = { from, workspace: build(...from) };
    return built.workspace;
}

const DAY = 86_400_000;

export function seenAgo(at?: string | null) {
    if (!at) return t.common.never;
    const ms = Date.now() - new Date(at).getTime();
    if (ms < 5 * 60_000) return t.common.now;
    if (ms < 3_600_000) return t.common.ago(Math.floor(ms / 60_000), 'min');
    if (ms < DAY) return t.common.ago(Math.floor(ms / 3_600_000), 'h');
    return t.common.ago(Math.floor(ms / DAY), 'day');
}

export function usePanel() {
    const { url } = usePage();
    const { pathname, searchParams } = new URL(url, 'http://localhost');
    const open = (spec: string | null, onSuccess?: () => void) => {
        const { panel: _, reply: __, page: ___, ...rest } = Object.fromEntries(searchParams);
        router.get(pathname, spec ? { ...rest, panel: spec } : rest, {
            preserveState: true,
            preserveScroll: true,
            replace: true,
            onSuccess,
        });
    };

    return [searchParams.get('panel'), open] as const;
}

export const messagePath = (ws: string, m: { id: string; convId: string; parentId?: string | null }) => {
    const thread = m.parentId ? `&panel=thread:${m.parentId}` : '';
    const reply = m.parentId && m.parentId !== m.id ? `&reply=${m.id}` : '';
    return `/w/${ws}/c/${m.convId}?from=${m.parentId ?? m.id}${thread}${reply}#m-${m.id}`;
};

export const lastConversation = {
    get: (ws: string) => localStorage.getItem(`last-conversation:${ws}`),
    set: (ws: string, id: string) => localStorage.setItem(`last-conversation:${ws}`, id),
};

export const lastWorkspace = {
    get: () => {
        try {
            return JSON.parse(localStorage.getItem('last-workspace') ?? 'null') as Pick<
                Workspace,
                'name' | 'initials'
            > | null;
        } catch {
            return null;
        }
    },
    set: (company: Pick<Workspace, 'name' | 'initials'>) =>
        localStorage.setItem('last-workspace', JSON.stringify(company)),
};

export const openDm = (ws: string, ...userIds: string[]) =>
    router.post(`/w/${ws}/dms`, { user_ids: userIds.map(Number) });

export interface WorkspaceActions {
    send: (
        convId: string,
        text: string,
        parentId?: string,
        attachments?: Attachment[],
        replyTo?: Message['replyTo'],
        keepDraft?: boolean,
    ) => void;
    retry: (id: string) => void;
    discard: (id: string) => void;
    edit: (id: string, text: string, onSuccess: () => void) => void;
    remove: (id: string) => void;
    togglePin: (id: string) => void;
    toggleSave: (id: string) => void;
    react: (id: string, emoji: string) => void;
    setDraft: (key: string, text: string) => void;
}

export const WorkspaceActionsContext = createContext<WorkspaceActions | null>(null);
export const useWorkspaceActions = () => useContext(WorkspaceActionsContext);

const quiet = { preserveScroll: true, preserveState: true } as const;
const only = (...props: string[]) => ({ ...quiet, async: true, only: [...props, 'items'] });
const PIN_PROPS = [...MESSAGE_PROPS, 'pinned'];
const draftTimers = new Map<string, ReturnType<typeof setTimeout>>();

export function serverActions(ws: string, me: string, messages: Message[], saved: string[]): WorkspaceActions {
    const message = (id: string) => `/w/${ws}/messages/${id}`;
    return {
        send: (convId, text, parentId, files, replyTo, keepDraft = false) => {
            // Sending drops the draft on the server: a save still waiting would bring it back.
            if (!keepDraft) clearTimeout(draftTimers.get(parentId ? `thread:${parentId}` : convId));
            const clientId = crypto.randomUUID();
            enqueue(
                ws,
                {
                    id: `local:${clientId}`,
                    convId,
                    userId: me,
                    parentId,
                    replyTo,
                    ts: new Date().toISOString(),
                    text,
                    reactions: [],
                    attachments: files,
                },
                `/w/${ws}/c/${convId}/messages`,
                {
                    body: text,
                    parent_id: parentId ? Number(parentId) : null,
                    reply_to_id: replyTo ? Number(replyTo.id) : null,
                    client_id: clientId,
                    keep_draft: keepDraft,
                    attachment_ids: (files ?? []).map((f) => Number(f.id)),
                },
            );
        },
        retry: resend,
        discard,
        edit: (id, text, onSuccess) =>
            router.patch(
                message(id),
                { body: text },
                { ...only(...PIN_PROPS, 'conversations', 'dms'), ...refused, onSuccess },
            ),
        remove: (id) => router.delete(message(id), quiet),
        togglePin: (id) =>
            messages.find((m) => m.id === id)?.pinned
                ? router.delete(`${message(id)}/pin`, only(...PIN_PROPS))
                : router.post(`${message(id)}/pin`, {}, only(...PIN_PROPS)),
        toggleSave: (id) =>
            saved.includes(id)
                ? router.delete(`${message(id)}/save`, only('saved'))
                : router.post(`${message(id)}/save`, {}, only('saved')),
        react: (id, emoji) =>
            messages.find((m) => m.id === id)?.reactions.some((r) => r.emoji === emoji && r.users.includes(me))
                ? router.delete(`${message(id)}/reactions`, { ...only(...MESSAGE_PROPS), data: { emoji } })
                : router.post(`${message(id)}/reactions`, { emoji }, only(...MESSAGE_PROPS)),
        setDraft: (key, text) => {
            const parent = key.startsWith('thread:') ? key.slice('thread:'.length) : null;
            const convId = parent ? messages.find((m) => m.id === parent)?.convId : key;
            if (!convId) return;
            clearTimeout(draftTimers.get(key));
            draftTimers.set(
                key,
                setTimeout(
                    () =>
                        router.post(
                            `/w/${ws}/drafts`,
                            { conversation_id: Number(convId), parent_id: parent ? Number(parent) : null, body: text },
                            { ...quiet, only: ['drafts'], async: true },
                        ),
                    800,
                ),
            );
        },
    };
}

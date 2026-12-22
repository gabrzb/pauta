import { router, usePage } from '@inertiajs/react';
import { createContext, useContext } from 'react';
import { enqueue, resend, useOnlineIds, useOutbox } from '@/lib/realtime';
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

export const ROLE_LABELS: Record<Role, string> = {
    owner: 'Proprietária',
    admin: 'Administrador',
    member: 'Membro',
    guest: 'Convidado',
    messages_only: 'Só mensagens',
};

export const DEFAULT_PREFS: Prefs = {
    theme: 'sistema',
    density: 'compacta',
    notify: 'mencoes',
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
    lastSeen: 'agora',
});

const removedUser = (id: string): User => ({
    id,
    name: 'Pessoa removida',
    initials: '?',
    title: '',
    email: '',
    presence: 'offline',
    lastSeen: '',
});

/**
 * Reads the workspace data from the Inertia props (replaces the prototype's store).
 * Until each module has a backend, its lists arrive empty.
 */
export function useWorkspace() {
    const { props, url } = usePage<WorkspaceProps>();
    const ws = url.match(/^\/w\/([^/?#]+)/)?.[1] ?? '';
    const onlineIds = useOnlineIds();
    const members = (props.members ?? []).map((u) => ({
        ...u,
        presence: onlineIds?.has(u.id) ? ('online' as const) : u.presence,
        lastSeen: seenAgo(u.lastSeenAt),
    }));
    const outgoing = useOutbox()
        .filter((o) => o.ws === ws)
        .map((o) => o.msg);
    const self = fromAuthUser(props.auth.user);
    const me = props.me ?? {
        ...self,
        ...members.find((u) => u.id === self.id),
        presence: 'online' as const,
        role: props.role,
    };
    // The open conversation is being read: the sidebar was counted before the server marked it.
    const open = url.match(/\/c\/(\d+)/)?.[1];
    const convs = (props.conversations ?? []).map((c) => (c.id === open ? { ...c, unread: 0, mentions: 0 } : c));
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
        myGroup: props.myGroup,
        drafts: props.drafts ?? {},
        saved: props.saved ?? [],
        groupHandles: props.groupHandles ?? [],
        prefs: props.prefs ?? DEFAULT_PREFS,
        isAdmin: me.role === 'owner' || me.role === 'admin',
        isRestricted: me.role === 'messages_only',
        can: (k: PermKey) => props.can?.[k] ?? false,
        user: (id: string) => members.find((u) => u.id === id) ?? removedUser(id),
        conv: (id: string): Conversation | undefined => all.find((c) => c.id === id),
        unread: (convId: string) => all.find((c) => c.id === convId)?.unread ?? 0,
    };
}

const DAY = 86_400_000;

/** "agora", "há 5 min", "há 2 h", "há 3 dias" or "nunca". */
export function seenAgo(at?: string | null) {
    if (!at) return 'nunca';
    const ms = Date.now() - new Date(at).getTime();
    if (ms < 5 * 60_000) return 'agora';
    if (ms < 3_600_000) return `há ${Math.floor(ms / 60_000)} min`;
    if (ms < DAY) return `há ${Math.floor(ms / 3_600_000)} h`;
    const days = Math.floor(ms / DAY);
    return days === 1 ? 'há 1 dia' : `há ${days} dias`;
}

/** Side panel opened by the ?painel= parameter (thread:id, perfil:id, detalhes:id). */
export function usePanel() {
    const { url } = usePage();
    const { pathname, searchParams } = new URL(url, 'http://localhost');
    const open = (spec: string | null) => {
        const { painel: _, ...rest } = Object.fromEntries(searchParams);
        router.get(pathname, spec ? { ...rest, painel: spec } : rest, {
            preserveState: true,
            preserveScroll: true,
            replace: true,
        });
    };

    return [searchParams.get('painel'), open] as const;
}

/** Where a message is read: its conversation loaded since it, with the thread open when it's a reply. */
export const messagePath = (ws: string, m: { id: string; convId: string; parentId?: string | null }) =>
    `/w/${ws}/c/${m.convId}?desde=${m.parentId ?? m.id}${m.parentId ? `&painel=thread:${m.parentId}` : ''}#m-${m.id}`;

/** The conversation last open in each workspace, kept in this browser. */
export const lastConversation = {
    get: (ws: string) => localStorage.getItem(`last-conversation:${ws}`),
    set: (ws: string, id: string) => localStorage.setItem(`last-conversation:${ws}`, id),
};

/** The company last open in this browser, for the seal on the login page. */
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

/** Opens the DM with these people (a group DM for several), creating it the first time. */
export const openDm = (ws: string, ...userIds: string[]) =>
    router.post(`/w/${ws}/dms`, { user_ids: userIds.map(Number) });

/** Actions that change data. */
export interface WorkspaceActions {
    send: (
        convId: string,
        text: string,
        parentId?: string,
        attachments?: Attachment[],
        replyTo?: Message['replyTo'],
    ) => void;
    retry: (id: string) => void;
    edit: (id: string, text: string) => void;
    remove: (id: string) => void;
    togglePin: (id: string) => void;
    toggleSave: (id: string) => void;
    react: (id: string, emoji: string) => void;
    setDraft: (key: string, text: string) => void;
}

export const WorkspaceActionsContext = createContext<WorkspaceActions | null>(null);
export const useWorkspaceActions = () => useContext(WorkspaceActionsContext);

const quiet = { preserveScroll: true, preserveState: true } as const;
const draftTimers = new Map<string, ReturnType<typeof setTimeout>>();

/** The actions, sent to the workspace's server. */
export function serverActions(ws: string, me: string, messages: Message[], saved: string[]): WorkspaceActions {
    const message = (id: string) => `/w/${ws}/messages/${id}`;
    return {
        send: (convId, text, parentId, files, replyTo) => {
            // Sending drops the draft on the server: a save still waiting would bring it back.
            clearTimeout(draftTimers.get(parentId ? `thread:${parentId}` : convId));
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
                    attachment_ids: (files ?? []).map((f) => Number(f.id)),
                },
            );
        },
        retry: resend,
        edit: (id, text) => router.patch(message(id), { body: text }, quiet),
        remove: (id) => router.delete(message(id), quiet),
        togglePin: (id) =>
            messages.find((m) => m.id === id)?.pinned
                ? router.delete(`${message(id)}/pin`, quiet)
                : router.post(`${message(id)}/pin`, {}, quiet),
        toggleSave: (id) =>
            saved.includes(id)
                ? router.delete(`${message(id)}/save`, quiet)
                : router.post(`${message(id)}/save`, {}, quiet),
        react: (id, emoji) => router.post(`${message(id)}/reactions`, { emoji }, quiet),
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

import { router, usePage } from '@inertiajs/react';
import { createContext, useContext } from 'react';
import type { Attachment, AuthUser, Conversation, Message, PermKey, Prefs, Role, User, WorkspaceProps } from '@/types';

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
    color: '#78716C',
    title: '',
    email: u?.email ?? '',
    presence: 'online',
    lastSeen: 'agora',
});

const removedUser = (id: string): User => ({
    id,
    name: 'Pessoa removida',
    initials: '?',
    color: '#78716C',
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
    const members = props.members ?? [];
    const me = props.me ?? { ...fromAuthUser(props.auth.user), role: props.role };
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
        messages: props.messages ?? [],
        myGroup: props.myGroup,
        drafts: props.drafts ?? {},
        saved: props.saved ?? [],
        prefs: props.prefs ?? DEFAULT_PREFS,
        isAdmin: me.role === 'owner' || me.role === 'admin',
        isRestricted: me.role === 'messages_only',
        can: (k: PermKey) => props.can?.[k] ?? false,
        user: (id: string) => members.find((u) => u.id === id) ?? removedUser(id),
        conv: (id: string): Conversation | undefined => all.find((c) => c.id === id),
        unread: (convId: string) => all.find((c) => c.id === convId)?.unread ?? 0,
    };
}

/** Side panel opened by the ?painel= parameter (thread:id, perfil:id, detalhes:id). */
export function usePanel() {
    const { url } = usePage();
    const { pathname, searchParams } = new URL(url, 'http://localhost');
    const open = (spec: string | null) =>
        router.get(pathname, spec ? { painel: spec } : {}, {
            preserveState: true,
            preserveScroll: true,
            replace: true,
        });

    return [searchParams.get('painel'), open] as const;
}

/** Opens the DM with these people (a group DM for several), creating it the first time. */
export const openDm = (ws: string, ...userIds: string[]) =>
    router.post(`/w/${ws}/dms`, { user_ids: userIds.map(Number) });

/** Actions that change data. */
export interface WorkspaceActions {
    send: (convId: string, text: string, parentId?: string, attachments?: Attachment[]) => void;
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
export function serverActions(ws: string, messages: Message[], saved: string[]): WorkspaceActions {
    const message = (id: string) => `/w/${ws}/mensagens/${id}`;
    return {
        send: (convId, text, parentId) =>
            router.post(
                `/w/${ws}/c/${convId}/mensagens`,
                { body: text, parent_id: parentId ? Number(parentId) : null, client_id: crypto.randomUUID() },
                quiet,
            ),
        // shortcut: nothing fails locally until the offline queue arrives with Task 8.
        retry: () => {},
        edit: (id, text) => router.patch(message(id), { body: text }, quiet),
        remove: (id) => router.delete(message(id), quiet),
        togglePin: (id) =>
            messages.find((m) => m.id === id)?.pinned
                ? router.delete(`${message(id)}/fixada`, quiet)
                : router.post(`${message(id)}/fixada`, {}, quiet),
        toggleSave: (id) =>
            saved.includes(id)
                ? router.delete(`${message(id)}/salva`, quiet)
                : router.post(`${message(id)}/salva`, {}, quiet),
        react: (id, emoji) => router.post(`${message(id)}/reacoes`, { emoji }, quiet),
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
                            `/w/${ws}/rascunhos`,
                            { conversation_id: Number(convId), parent_id: parent ? Number(parent) : null, body: text },
                            { ...quiet, only: ['drafts'], async: true },
                        ),
                    800,
                ),
            );
        },
    };
}

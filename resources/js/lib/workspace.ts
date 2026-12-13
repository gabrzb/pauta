import { router, usePage } from '@inertiajs/react';
import { createContext, useContext } from 'react';
import type { Attachment, AuthUser, Conversation, PermKey, Prefs, Role, User, WorkspaceProps } from '@/types';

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
 * Lê os dados do workspace das props do Inertia (substitui o store do protótipo).
 * Enquanto o backend de cada módulo não existe, as listas chegam vazias.
 */
export function useWorkspace() {
    const { props, url } = usePage<WorkspaceProps>();
    const ws = url.match(/^\/w\/([^/?#]+)/)?.[1] ?? '';
    const members = props.members ?? [];
    const me = props.me ?? fromAuthUser(props.auth.user);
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

/** Painel lateral aberto pelo parâmetro ?painel= (thread:id, perfil:id, detalhes:id). */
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

/** Ações que mudam dados. Ficam nulas até o módulo ter backend; a UI esconde o que depende delas. */
export interface WorkspaceActions {
    send: (convId: string, text: string, parentId?: string, attachments?: Attachment[]) => void;
    retry: (id: string) => void;
    edit: (id: string, text: string) => void;
    remove: (id: string) => void;
    togglePin: (id: string) => void;
    toggleSave: (id: string) => void;
    react: (id: string, emoji: string) => void;
    setDraft: (key: string, text: string) => void;
    openDm: (userId: string) => void;
}

export const WorkspaceActionsContext = createContext<WorkspaceActions | null>(null);
export const useWorkspaceActions = () => useContext(WorkspaceActionsContext);

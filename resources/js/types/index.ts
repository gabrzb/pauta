export type Presence = 'online' | 'ausente' | 'offline';
export type Role = 'owner' | 'admin' | 'member' | 'guest' | 'messages_only';
export type PermKey =
    | 'attachments'
    | 'react'
    | 'edit_own'
    | 'dm_any'
    | 'browse_channels'
    | 'create_channels'
    | 'pin_and_channel_mention'
    | 'directory';

export interface AuthUser {
    id: number;
    name: string;
    email: string;
}

export interface User {
    id: string;
    name: string;
    initials: string;
    title: string;
    email: string;
    role?: Role;
    presence: Presence;
    status?: string;
    lastSeen: string;
    lastSeenAt?: string | null;
    avatar?: string;
}

export interface Workspace {
    id: string;
    name: string;
    initials: string;
    unread: number;
    unreadDms?: number;
    domain: string;
}

export interface Conversation {
    id: string;
    kind: 'canal' | 'dm' | 'grupo';
    name: string;
    topic?: string;
    description?: string;
    private?: boolean;
    members: string[];
    createdBy?: string;
    createdAt?: string;
    muted?: boolean;
    archived?: boolean;
    unread?: number;
    mentions?: number;
    last?: string;
    lastAt?: string;
}

export interface WorkspaceDms {
    workspace: string;
    conversations: Conversation[];
    people: User[];
}

export interface Note {
    id: string;
    convId: string;
    parentId?: string;
    ts: string;
    text: string;
    kind: 'mencao' | 'resposta';
    new: boolean;
    author: Pick<User, 'id' | 'name' | 'initials' | 'avatar'>;
    workspace: string;
    where: string;
}

export interface Attachment {
    id: string;
    name: string;
    size: number;
    kind: 'pdf' | 'imagem' | 'planilha' | 'texto';
}

export interface Reaction {
    emoji: string;
    users: string[];
}

export interface Message {
    id: string;
    convId: string;
    userId: string;
    ts: string;
    text: string;
    edited?: boolean;
    reactions: Reaction[];
    attachments?: Attachment[];
    pinned?: boolean;
    parentId?: string;
    replyTo?: { id: string; userId: string; text: string };
    links?: { id: string; channel: string; text: string }[];
    clientId?: string;
    status?: 'fila' | 'erro';
}

export interface Group {
    id: string;
    name: string;
    owner: string;
}

export interface Prefs {
    theme: 'claro' | 'escuro' | 'sistema';
    density: 'compacta' | 'confortavel';
    notify: 'tudo' | 'mencoes' | 'nada';
    sound: boolean;
    email: boolean;
    quietFrom: string;
    quietTo: string;
    enterSends: boolean;
    timezone?: string;
}

export type WorkspaceProps = {
    workspace?: Workspace;
    workspaces?: Workspace[];
    me?: User;
    members?: User[];
    conversations?: Conversation[];
    otherChannels?: Conversation[];
    messages?: Message[];
    myGroup?: Group;
    drafts?: Record<string, string>;
    saved?: string[];
    role?: Role;
    can?: Partial<Record<PermKey, boolean>>;
    prefs?: Prefs;
    groupHandles?: { name: string; handle: string }[];
    findable?: User[];
    newMentions?: number;
    mentions?: Note[];
    dms?: WorkspaceDms[];
};

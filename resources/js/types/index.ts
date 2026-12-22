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
    /** Names the person's photo; empty or missing when they have none. */
    avatar?: string;
}

export interface Workspace {
    id: string;
    name: string;
    initials: string;
    unread: number;
    /** How much of unread is in DMs. */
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
    /** Unread messages that mention me, @canal or a group of mine. */
    mentions?: number;
    last?: string;
    lastAt?: string;
}

/** The DMs of one workspace, by its slug, with the people in them. */
export interface WorkspaceDms {
    workspace: string;
    conversations: Conversation[];
    people: User[];
}

/** A mention, or a reply to a thread of mine, from any of my workspaces. */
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
    /** "#produto", or empty in a DM. */
    where: string;
}

export interface Attachment {
    id: string;
    name: string;
    /** In bytes. */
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
    /** The message this one answers in the conversation, outside a thread; text is empty once deleted. */
    replyTo?: { id: string; userId: string; text: string };
    /** The messages this one links to, among those I may read; channel is empty in a DM. */
    links?: { id: string; channel: string; text: string }[];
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

/** Props of the /w/{ws} pages. Each task starts sending its own; anything missing is treated as empty. */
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
    /** The groups the composer suggests after an "@". */
    groupHandles?: { name: string; handle: string }[];
    /** Whom a people picker lists; only there once one opened. */
    findable?: User[];
    /** How many mentions I haven't read, in every workspace. */
    newMentions?: number;
    /** The latest mentions; only there once the inbox opened. */
    mentions?: Note[];
    /** Sent with the DMs page and with each DM. */
    dms?: WorkspaceDms[];
};

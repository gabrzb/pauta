export type Presence = 'online' | 'offline';
export const ROLES = ['owner', 'admin', 'member', 'guest', 'messages_only'] as const;
export type Role = (typeof ROLES)[number];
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
    kind: 'channel' | 'dm' | 'group';
    name: string;
    topic?: string;
    description?: string;
    private?: boolean;
    /** Empty for the channels of the lists: only the open conversation tells who is in them. */
    members: string[];
    memberCount: number;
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
    kind: 'mention' | 'reply';
    new: boolean;
    author: Pick<User, 'id' | 'name' | 'initials' | 'avatar'>;
    workspace: string;
    where: string;
}

export interface Attachment {
    id: string;
    name: string;
    size: number;
    kind: 'pdf' | 'image' | 'spreadsheet' | 'text';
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
    thread?: { replies: number; users: string[]; last: string };
    status?: 'queued' | 'failed';
}

export interface Prefs {
    theme: 'light' | 'dark' | 'system';
    density: 'compact' | 'comfortable';
    notify: 'all' | 'mentions' | 'none';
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

export interface Language {
    tag: string;
    own: 'pt' | 'en' | 'es' | null;
    general: 'pt' | 'en' | 'es';
}

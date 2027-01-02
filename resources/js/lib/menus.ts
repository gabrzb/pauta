import { Bookmark, MessagesSquare, Paperclip, PencilLine, Settings, User, Users } from 'lucide-react';
import { t } from '@/lang';

export const PERSONAL = [
    { to: '/threads', label: t.chat.threads, icon: MessagesSquare },
    { to: '/drafts', label: t.common.drafts, icon: PencilLine },
    { to: '/saved', label: t.common.savedItems, icon: Bookmark },
    { to: '/files', label: t.common.files, icon: Paperclip },
    { to: '/people', label: t.common.people, icon: Users },
];

export const SETTINGS = [
    { to: '/profile', label: t.common.profile, icon: User },
    { to: '/preferences', label: t.common.preferences, icon: Settings },
];

import { ChevronRight, Crown, MessageSquareLock, ShieldCheck, User as UserIcon, UsersRound } from 'lucide-react';
import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { ROLE_LABELS, initials } from '@/lib/workspace';
import type { Role, User } from '@/types';

export interface GroupChannel {
    id: string;
    name: string;
    topic: string;
    members: number;
}

export interface Group {
    id: string;
    name: string;
    handle: string;
    profile: Role;
    unit: string;
    description: string;
    color: string;
    owner: string;
    createdAt: string;
    members: string[];
    channels: GroupChannel[];
}

// Person is a row of people.List, as the admin screens receive it.
export interface Person {
    user_id: number;
    name: string;
    email: string;
    role: Role;
    title: string;
    last_seen_at: string | null;
}

export const PROFILES: { value: Role; desc: string }[] = [
    {
        value: 'messages_only',
        desc: 'Envia e responde mensagens nos canais do grupo e em DMs. Não cria canais, não entra em outros canais e não vê a administração.',
    },
    { value: 'member', desc: 'Cria canais, convida pessoas, fixa mensagens e explora todos os canais públicos.' },
    { value: 'admin', desc: 'Tudo do Membro, mais gerenciar pessoas, grupos e permissões.' },
];

const PROFILE_ICON: Record<Role, typeof UserIcon> = {
    messages_only: MessageSquareLock,
    member: UserIcon,
    admin: ShieldCheck,
    owner: Crown,
    guest: UserIcon,
};

export function ProfileBadge({ profile }: { profile: Role }) {
    const Icon = PROFILE_ICON[profile];
    return (
        <span className="inline-flex h-6 items-center gap-1 rounded-full border bg-muted px-2 text-xs font-semibold whitespace-nowrap">
            <Icon className="size-3" />
            {ROLE_LABELS[profile]}
        </span>
    );
}

export function ProfileIcon({ profile, className }: { profile: Role; className?: string }) {
    const Icon = PROFILE_ICON[profile];
    return <Icon className={className} />;
}

export function GroupIcon({ g, size = 32 }: { g: Group; size?: number }) {
    return (
        <span
            aria-hidden
            className="grid shrink-0 place-items-center rounded-lg text-white"
            style={{ background: g.color, width: size, height: size }}
        >
            <UsersRound style={{ width: size * 0.5, height: size * 0.5 }} />
        </span>
    );
}

export const asUser = (p: Person): User => ({
    id: String(p.user_id),
    name: p.name,
    initials: initials(p.name),
    title: p.title,
    email: p.email,
    presence: 'offline',
    lastSeen: '',
});

export function Trail({ ws, children }: { ws: string; children: ReactNode }) {
    return (
        <nav aria-label="Trilha" className="flex items-center gap-1.5 text-sm">
            <Link href={`/w/${ws}/admin/groups`} className="text-primary hover:underline">
                Grupos
            </Link>
            <ChevronRight className="size-3 text-muted-foreground" />
            <span className="text-muted-foreground">{children}</span>
        </nav>
    );
}

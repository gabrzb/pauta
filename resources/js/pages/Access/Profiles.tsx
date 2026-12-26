import { useState } from 'react';
import { Link, router } from '@inertiajs/react';
import { ChevronRight, CircleAlert, Crown, Lock, MessageSquareLock, ShieldCheck, User, UsersRound } from 'lucide-react';
import type { Group } from '@/components/groups';
import { Button } from '@/components/ui/button';
import { Switch } from '@/components/ui/switch';
import { usePlatform } from '@/lib/platform';
import { ROLE_LABELS, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import type { PermKey, Role } from '@/types';
import { t } from '@/lang';

type Editable = 'messages_only' | 'member' | 'guest';
type Profile = Record<PermKey, boolean>;

interface Props {
    profiles: Record<Editable, Profile>;
    counts: Partial<Record<Role, number>>;
    groups: Group[];
}

const ORDER: Role[] = ['messages_only', 'member', 'guest', 'admin', 'owner'];
const ICON = { messages_only: MessageSquareLock, member: User, guest: User, admin: ShieldCheck, owner: Crown };
const DESC: Record<Role, string> = {
    messages_only: t.groups.about.messages_only,
    member: t.groups.about.member,
    guest: t.groups.about.guest,
    admin: t.groups.about.admin,
    owner: t.groups.about.owner,
};
const PERMS: { key: PermKey | 'send'; label: string; desc?: string; section: string }[] = [
    {
        key: 'send',
        label: t.groups.permissions.send,
        desc: t.groups.permissions.sendHelp,
        section: t.common.messages,
    },
    {
        key: 'attachments',
        label: t.groups.permissions.attach,
        desc: t.groups.permissions.attachHelp,
        section: t.common.messages,
    },
    { key: 'react', label: t.groups.permissions.react, section: t.common.messages },
    {
        key: 'edit_own',
        label: t.groups.permissions.edit,
        desc: t.groups.permissions.editHelp,
        section: t.common.messages,
    },
    {
        key: 'dm_any',
        label: t.groups.permissions.dm,
        desc: t.groups.permissions.dmHelp,
        section: t.common.messages,
    },
    { key: 'browse_channels', label: t.groups.permissions.browse, section: t.groups.structure },
    { key: 'create_channels', label: t.groups.permissions.create, section: t.groups.structure },
    { key: 'pin_and_channel_mention', label: t.groups.permissions.pin, section: t.groups.structure },
    {
        key: 'directory',
        label: t.groups.permissions.directory,
        desc: t.groups.permissions.directoryHelp,
        section: t.groups.visibility,
    },
];
const SECTIONS = [...new Set(PERMS.map((p) => p.section))];

export default function Profiles({ profiles, counts, groups }: Props) {
    const { ws } = useWorkspace();
    const { maxFileMb } = usePlatform();
    const [sel, setSel] = useState<Role>('messages_only');
    const saved = sel in profiles ? profiles[sel as Editable] : null;
    const [draft, setDraft] = useState<Profile>(profiles.messages_only);
    const [processing, setProcessing] = useState(false);
    const changes = saved ? (Object.keys(saved) as PermKey[]).filter((k) => draft[k] !== saved[k]).length : 0;
    const affected = counts[sel] ?? 0;
    const pick = (role: Role) => {
        setSel(role);
        if (role in profiles) setDraft(profiles[role as Editable]);
    };
    const save = () =>
        router.put(
            `/w/${ws}/admin/roles/${sel}`,
            { permissions: draft },
            { preserveScroll: true, onStart: () => setProcessing(true), onFinish: () => setProcessing(false) },
        );

    return (
        <div className="space-y-5 p-4 md:p-8">
            <div className="min-w-0">
                <h1 className="text-xl font-bold md:text-[22px]">{t.common.accessProfiles}</h1>
                <p className="text-muted-foreground">{t.groups.profilesSub}</p>
            </div>
            <div className="grid gap-5 lg:grid-cols-[280px_1fr]">
                <div className="space-y-2">
                    {ORDER.map((role) => {
                        const Icon = ICON[role];
                        const n = counts[role] ?? 0;
                        const on = sel === role;
                        return (
                            <button
                                key={role}
                                onClick={() => pick(role)}
                                aria-pressed={on}
                                className={cn(
                                    'flex w-full items-center gap-2.5 rounded-lg border p-3 text-left outline-none focus-visible:ring-2 focus-visible:ring-ring',
                                    on ? 'border-primary bg-sidebar-accent' : 'bg-card hover:bg-accent/50',
                                )}
                            >
                                <Icon className={cn('size-4.5', on && 'text-primary')} />
                                <span className="flex-1">
                                    <span className={cn('block font-bold', on && 'text-primary')}>
                                        {ROLE_LABELS[role]}
                                    </span>
                                    <span className="text-xs text-muted-foreground">{t.common.peopleCount(n)}</span>
                                </span>
                                <ChevronRight className="size-3.5 text-muted-foreground" />
                            </button>
                        );
                    })}
                    <div className="space-y-2 rounded-lg border bg-card p-3">
                        <h2 className="font-bold">{t.groups.groupsWith}</h2>
                        {groups
                            .filter((g) => g.profile === sel)
                            .map((g) => (
                                <Link
                                    key={g.id}
                                    href={`/w/${ws}/admin/groups/${g.id}`}
                                    className="flex items-center gap-2 text-primary hover:underline"
                                >
                                    <UsersRound className="size-3.5 text-muted-foreground" />
                                    <span className="flex-1">{g.name}</span>
                                    <span className="text-xs text-muted-foreground">{g.members.length}</span>
                                </Link>
                            ))}
                        {!groups.some((g) => g.profile === sel) && (
                            <p className="text-xs text-muted-foreground">{t.groups.noGroupUses}</p>
                        )}
                    </div>
                </div>

                <section className="overflow-hidden rounded-lg border bg-card" aria-labelledby="profile-title">
                    <header className="border-b p-4">
                        <h2 id="profile-title" className="text-lg font-bold">
                            {ROLE_LABELS[sel]}
                        </h2>
                        <p className="text-xs text-muted-foreground">{DESC[sel]}</p>
                    </header>
                    {SECTIONS.map((sec) => (
                        <div key={sec}>
                            <h3 className="border-b bg-muted px-4 py-2 text-xs font-bold text-muted-foreground uppercase">
                                {sec}
                            </h3>
                            {PERMS.filter((p) => p.section === sec).map((p) => {
                                const fixed = p.key === 'send' || !saved;
                                const on = p.key === 'send' || !saved ? true : draft[p.key];
                                return (
                                    <label key={p.key} className="flex items-center gap-3 border-b px-4 py-2.5">
                                        <span className="flex-1">
                                            <span className="block font-semibold">{p.label}</span>
                                            {p.desc && (
                                                <span className="text-xs text-muted-foreground">
                                                    {p.desc}
                                                    {p.key === 'attachments' && ` ${t.groups.fileLimit(maxFileMb)}`}
                                                </span>
                                            )}
                                        </span>
                                        {fixed && (
                                            <span className="flex items-center gap-1 text-[11px] text-muted-foreground">
                                                <Lock className="size-3" />
                                                {t.groups.always}
                                            </span>
                                        )}
                                        <Switch
                                            checked={on}
                                            disabled={fixed}
                                            onCheckedChange={(v) =>
                                                p.key !== 'send' && setDraft({ ...draft, [p.key]: v })
                                            }
                                        />
                                    </label>
                                );
                            })}
                        </div>
                    ))}
                    {saved && (
                        <footer className="flex flex-wrap items-center gap-2 bg-muted px-4 py-3">
                            <p className="flex flex-1 items-center gap-1.5 text-xs font-semibold">
                                {changes ? (
                                    <>
                                        <CircleAlert className="size-3.5" />
                                        {t.groups.unsaved(changes, t.common.peopleCount(affected))}
                                    </>
                                ) : (
                                    <span className="font-normal text-muted-foreground">{t.groups.unchanged}</span>
                                )}
                            </p>
                            <Button size="sm" variant="outline" disabled={!changes} onClick={() => setDraft(saved)}>
                                {t.groups.discard}
                            </Button>
                            <Button size="sm" disabled={!changes || processing} onClick={save}>
                                {t.groups.saveProfile}
                            </Button>
                        </footer>
                    )}
                </section>
            </div>
        </div>
    );
}

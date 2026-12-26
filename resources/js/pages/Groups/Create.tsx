import { useState } from 'react';
import { Link, useForm } from '@inertiajs/react';
import { Check, Hash, X } from 'lucide-react';
import { Avatar } from '@/components/avatar';
import { PROFILES, ProfileIcon, Trail, type Group, type GroupChannel, type Person } from '@/components/groups';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { asUser, ROLE_LABELS, useWorkspace } from '@/lib/workspace';
import { cn } from '@/lib/utils';
import type { Role } from '@/types';
import { SearchInput } from '@/components/search-input';
import { t } from '@/lang';

interface Props {
    groups: Group[];
    people: Person[];
    channels: GroupChannel[];
}

// Matches the server's fallback, so the hint shows the handle that will be saved.
const slugify = (s: string) =>
    s
        .toLowerCase()
        .normalize('NFD')
        .replace(/[̀-ͯ]/g, '')
        .replace(/[^a-z0-9]+/g, '-')
        .slice(0, 40)
        .replace(/^-+|-+$/g, '');

export default function NewGroup({ groups, people, channels }: Props) {
    const { ws } = useWorkspace();
    const [q, setQ] = useState('');
    const form = useForm({
        name: '',
        handle: '',
        description: '',
        unit: '',
        owner_id: null as number | null,
        profile: 'messages_only' as Role,
        user_ids: [] as number[],
        channel_ids: [] as number[],
        own_channel: true,
    });
    const d = form.data;
    const slug = slugify(d.handle || d.name);
    const taken = groups.some((g) => g.handle === slug);
    const candidates = people.filter(
        (p) => p.role !== 'owner' && `${p.name} ${p.title}`.toLowerCase().includes(q.toLowerCase()),
    );
    const groupOf = (id: number) => groups.find((g) => g.members.includes(String(id)));
    const valid = d.name.trim().length >= 3 && slug.length >= 2 && !taken && d.user_ids.length > 0;
    const allOn = candidates.length > 0 && candidates.every((p) => d.user_ids.includes(p.user_id));
    const togglePerson = (id: number, on: boolean) =>
        form.setData('user_ids', on ? [...d.user_ids, id] : d.user_ids.filter((x) => x !== id));
    const handleError = taken ? t.groups.handleTaken : form.errors.handle;

    return (
        <form
            className="flex min-h-0 flex-1 flex-col"
            onSubmit={(e) => {
                e.preventDefault();
                if (!valid) return;
                form.transform((data) => ({ ...data, handle: slug }));
                form.post(`/w/${ws}/admin/groups`);
            }}
        >
            <div className="flex-1 space-y-4 overflow-y-auto p-4 md:p-6">
                <Trail ws={ws}>{t.groups.new}</Trail>
                <h2 className="text-xl font-bold">{t.groups.new}</h2>
                <div className="grid grid-cols-1 gap-5 xl:grid-cols-[minmax(0,1fr)_420px]">
                    <div className="space-y-4">
                        <fieldset className="min-w-0 space-y-3 rounded-lg border bg-card p-4">
                            <legend className="sr-only">{t.groups.info}</legend>
                            <h3 className="font-bold">{t.groups.info}</h3>
                            <div className="grid gap-3 sm:grid-cols-2">
                                <div className="space-y-1.5">
                                    <Label htmlFor="g-name">{t.groups.groupName}</Label>
                                    <Input
                                        id="g-name"
                                        autoFocus
                                        placeholder={t.groups.groupNameExample}
                                        value={d.name}
                                        onChange={(e) => form.setData('name', e.target.value)}
                                        aria-invalid={!!form.errors.name}
                                    />
                                    {form.errors.name && <p className="text-xs text-destructive">{form.errors.name}</p>}
                                </div>
                                <div className="space-y-1.5">
                                    <Label htmlFor="g-handle">{t.groups.handle}</Label>
                                    <div className="relative">
                                        <span className="absolute top-1/2 left-2.5 -translate-y-1/2 font-mono text-muted-foreground">
                                            @
                                        </span>
                                        <Input
                                            id="g-handle"
                                            className="pl-7 font-mono"
                                            placeholder={slug || 'motoristas-cwb'}
                                            value={d.handle}
                                            onChange={(e) =>
                                                form.setData(
                                                    'handle',
                                                    e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, ''),
                                                )
                                            }
                                            aria-invalid={!!handleError}
                                            aria-describedby="g-handle-hint"
                                        />
                                    </div>
                                    <p
                                        id="g-handle-hint"
                                        className={cn(
                                            'text-xs',
                                            handleError ? 'text-destructive' : 'text-muted-foreground',
                                        )}
                                    >
                                        {handleError ?? (slug ? t.groups.handleUse(slug) : t.groups.handleHelp)}
                                    </p>
                                </div>
                            </div>
                            <div className="space-y-1.5">
                                <Label htmlFor="g-desc">{t.common.description}</Label>
                                <Textarea
                                    id="g-desc"
                                    placeholder={t.groups.descriptionExample}
                                    value={d.description}
                                    onChange={(e) => form.setData('description', e.target.value)}
                                />
                            </div>
                            <div className="grid gap-3 sm:grid-cols-2">
                                <div className="space-y-1.5">
                                    <Label htmlFor="g-unit">{t.groups.unit}</Label>
                                    <Input
                                        id="g-unit"
                                        placeholder={t.groups.unitExample}
                                        value={d.unit}
                                        onChange={(e) => form.setData('unit', e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1.5">
                                    <Label htmlFor="g-owner">{t.groups.owner}</Label>
                                    <select
                                        id="g-owner"
                                        value={d.owner_id ?? ''}
                                        onChange={(e) =>
                                            form.setData('owner_id', e.target.value ? Number(e.target.value) : null)
                                        }
                                        className="h-8 w-full rounded-md border bg-background px-2"
                                    >
                                        <option value="">{t.groups.nobody}</option>
                                        {people
                                            .filter((p) => p.role !== 'messages_only')
                                            .map((p) => (
                                                <option key={p.user_id} value={p.user_id}>
                                                    {p.name}
                                                </option>
                                            ))}
                                    </select>
                                </div>
                            </div>
                        </fieldset>
                        <fieldset className="min-w-0 space-y-3 rounded-lg border bg-card p-4">
                            <legend className="sr-only">{t.common.accessProfile}</legend>
                            <div>
                                <h3 className="font-bold">{t.common.accessProfile}</h3>
                                <p className="text-xs text-muted-foreground">{t.groups.profileScope}</p>
                            </div>
                            <div role="radiogroup" aria-label={t.common.accessProfile} className="space-y-2">
                                {PROFILES.map((o) => {
                                    const on = d.profile === o.value;
                                    return (
                                        <label
                                            key={o.value}
                                            className={cn(
                                                'flex cursor-pointer gap-3 rounded-lg border p-3 has-focus-visible:ring-2 has-focus-visible:ring-ring',
                                                on ? 'border-primary bg-sidebar-accent' : 'hover:bg-accent/50',
                                            )}
                                        >
                                            <input
                                                type="radio"
                                                name="profile"
                                                className="mt-1 accent-primary"
                                                checked={on}
                                                onChange={() => form.setData('profile', o.value)}
                                            />
                                            <ProfileIcon
                                                profile={o.value}
                                                className={cn('mt-0.5 size-4.5 shrink-0', on && 'text-primary')}
                                            />
                                            <span>
                                                <span className="block font-bold">{ROLE_LABELS[o.value]}</span>
                                                <span className="text-xs leading-relaxed text-muted-foreground">
                                                    {o.desc}
                                                </span>
                                            </span>
                                        </label>
                                    );
                                })}
                            </div>
                        </fieldset>
                    </div>
                    <div className="space-y-4">
                        <fieldset className="min-w-0 space-y-3 rounded-lg border bg-card p-4">
                            <legend className="sr-only">{t.common.people}</legend>
                            <h3 className="font-bold">{t.groups.selected(d.user_ids.length)}</h3>
                            <SearchInput
                                label={t.common.searchPeople}
                                placeholder={t.common.nameOrTitle}
                                value={q}
                                onChange={setQ}
                            />
                            <div className="overflow-hidden rounded-md border">
                                <label className="flex items-center gap-2.5 border-b bg-muted px-3 py-2 text-xs font-semibold">
                                    <Checkbox
                                        checked={allOn}
                                        indeterminate={!allOn && candidates.some((p) => d.user_ids.includes(p.user_id))}
                                        onCheckedChange={(v) =>
                                            form.setData(
                                                'user_ids',
                                                v
                                                    ? [...new Set([...d.user_ids, ...candidates.map((p) => p.user_id)])]
                                                    : d.user_ids.filter(
                                                          (x) => !candidates.some((p) => p.user_id === x),
                                                      ),
                                            )
                                        }
                                    />
                                    <span className="flex-1">{q ? t.groups.resultOf(q) : t.groups.everyone}</span>
                                    <span className="font-normal text-muted-foreground">{candidates.length}</span>
                                </label>
                                <ul className="max-h-72 overflow-y-auto">
                                    {candidates.map((p) => {
                                        const g = groupOf(p.user_id);
                                        return (
                                            <li key={p.user_id}>
                                                <label className="flex cursor-pointer items-center gap-2.5 border-b px-3 py-2 last:border-0 hover:bg-accent/50">
                                                    <Checkbox
                                                        checked={d.user_ids.includes(p.user_id)}
                                                        onCheckedChange={(v) => togglePerson(p.user_id, !!v)}
                                                    />
                                                    <Avatar user={asUser(p)} size={26} />
                                                    <span className="min-w-0 flex-1">
                                                        <span className="block font-semibold">{p.name}</span>
                                                        <span className="block truncate text-[11px] text-muted-foreground">
                                                            {p.title || p.email}
                                                            {g ? t.groups.alreadyIn(g.name) : ''}
                                                        </span>
                                                    </span>
                                                </label>
                                            </li>
                                        );
                                    })}
                                </ul>
                            </div>
                            {form.errors.user_ids && <p className="text-xs text-destructive">{form.errors.user_ids}</p>}
                        </fieldset>
                        <fieldset className="min-w-0 space-y-3 rounded-lg border bg-card p-4">
                            <legend className="sr-only">{t.groups.autoChannels}</legend>
                            <div>
                                <h3 className="font-bold">{t.groups.autoChannels}</h3>
                                <p className="text-xs text-muted-foreground">{t.groups.autoChannelsHelp}</p>
                            </div>
                            <div className="flex flex-wrap gap-1.5">
                                {channels
                                    .filter((c) => d.channel_ids.includes(Number(c.id)))
                                    .map((c) => (
                                        <span
                                            key={c.id}
                                            className="inline-flex h-6.5 items-center max-md:h-9 gap-1 rounded-md border bg-muted px-2 text-xs font-semibold"
                                        >
                                            <Hash className="size-3" />
                                            {c.name}
                                            <button
                                                type="button"
                                                aria-label={t.groups.removeNamed(c.name)}
                                                className="max-md:-mr-2 max-md:p-2"
                                                onClick={() =>
                                                    form.setData(
                                                        'channel_ids',
                                                        d.channel_ids.filter((x) => x !== Number(c.id)),
                                                    )
                                                }
                                            >
                                                <X className="size-3" />
                                            </button>
                                        </span>
                                    ))}
                                <select
                                    aria-label={t.groups.addChannel}
                                    value=""
                                    onChange={(e) =>
                                        e.target.value &&
                                        form.setData('channel_ids', [...d.channel_ids, Number(e.target.value)])
                                    }
                                    className="h-6.5 rounded-md border border-dashed bg-transparent px-2 text-xs max-md:text-base"
                                >
                                    <option value="">{t.groups.plusChannel}</option>
                                    {channels
                                        .filter((c) => !d.channel_ids.includes(Number(c.id)))
                                        .map((c) => (
                                            <option key={c.id} value={c.id}>
                                                #{c.name}
                                            </option>
                                        ))}
                                </select>
                            </div>
                            <label className="flex items-center gap-2 text-sm">
                                <Switch
                                    checked={d.own_channel}
                                    onCheckedChange={(v) => form.setData('own_channel', v)}
                                />
                                {t.groups.ownChannel(slug)}
                            </label>
                        </fieldset>
                    </div>
                </div>
            </div>
            <div className="sticky bottom-0 flex flex-wrap items-center gap-2 border-t bg-background px-4 py-3 md:px-6">
                <p className="flex-1 text-muted-foreground">
                    {d.user_ids.length ? t.groups.willBeTold(d.user_ids.length) : t.groups.pickSomeone}
                </p>
                <Button type="button" variant="outline" render={<Link href={`/w/${ws}/admin/groups`} />}>
                    {t.common.cancel}
                </Button>
                <Button type="submit" disabled={!valid || form.processing}>
                    <Check />
                    {t.groups.create}
                </Button>
            </div>
        </form>
    );
}

import { useRef } from 'react';
import { Link, router, useForm } from '@inertiajs/react';
import { toast } from 'sonner';
import { LogOut, Settings } from 'lucide-react';
import { Avatar } from '@/components/avatar';
import { PageHeader } from '@/components/page';
import { PersonalLinks } from '@/components/sidebar';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { cn } from '@/lib/utils';
import { initials, useWorkspace } from '@/lib/workspace';
import { t } from '@/lang';

interface Props {
    profile: { name: string; email: string; title: string; status: string; avatar: string };
}

const SHORTCUTS = [
    t.people.statuses.meeting,
    t.people.statuses.focus,
    t.people.statuses.lunch,
    t.people.statuses.vacation,
];

export default function Profile({ profile }: Props) {
    const { ws, workspace, me, url } = useWorkspace();
    const photo = useRef<HTMLInputElement>(null);
    const form = useForm({ name: profile.name, title: profile.title, status: profile.status });
    const { name, title, status } = form.data;
    const editing = url.includes('?edit');
    const person = {
        id: me.id,
        avatar: profile.avatar,
        name,
        initials: initials(name),
        title,
        email: profile.email,
        presence: 'online' as const,
        lastSeen: '',
    };
    const row =
        'flex h-11 items-center gap-2.5 rounded-md px-2.5 text-base text-muted-foreground outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring';
    return (
        <>
            <div className={cn('contents', !editing && 'max-md:hidden')}>
                <PageHeader
                    title={t.people.yourProfile}
                    sub={t.people.visibleIn(workspace.name)}
                    back={`/w/${ws}/profile`}
                />
            </div>
            <div className="flex-1 overflow-y-auto">
                <div className={cn('md:hidden', editing && 'hidden')}>
                    <div className="flex items-center gap-3.5 border-b px-4 py-5">
                        <Avatar user={{ ...person, ...profile }} size={56} className="text-lg" />
                        <div className="min-w-0 flex-1">
                            <h1 className="truncate text-lg font-bold">{profile.name}</h1>
                            <p className="truncate text-muted-foreground">{profile.title || profile.email}</p>
                            {profile.status && <p className="truncate text-muted-foreground">{profile.status}</p>}
                        </div>
                        <Button variant="outline" size="sm" render={<Link href={`/w/${ws}/profile?edit`} />}>
                            {t.common.edit}
                        </Button>
                    </div>
                    <nav aria-label={t.common.you} className="flex flex-col px-1.5 py-2">
                        <PersonalLinks />
                        <div className="-mx-1.5 mt-2 flex flex-col border-t px-1.5 pt-2">
                            <Link href={`/w/${ws}/preferences`} className={row}>
                                <Settings className="size-5" aria-hidden />
                                {t.common.preferences}
                            </Link>
                            <button type="button" onClick={() => router.post('/logout')} className={row}>
                                <LogOut className="size-5" aria-hidden />
                                {t.common.logOut}
                            </button>
                        </div>
                    </nav>
                </div>
                <form
                    className={cn('space-y-5 p-4 md:max-w-xl md:p-6', !editing && 'max-md:hidden')}
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.patch(`/w/${ws}/profile`, { preserveScroll: true });
                    }}
                >
                    <div className="flex items-center gap-4">
                        <Avatar user={person} size={72} className="text-2xl" />
                        <Button type="button" variant="outline" size="sm" onClick={() => photo.current?.click()}>
                            {t.people.changePhoto}
                        </Button>
                        <input
                            ref={photo}
                            type="file"
                            accept="image/jpeg,image/png,image/gif"
                            hidden
                            aria-label={t.people.photo}
                            onChange={(e) => {
                                const file = e.target.files?.[0];
                                e.target.value = '';
                                if (file)
                                    router.post(
                                        `/w/${ws}/profile/avatar`,
                                        { avatar: file },
                                        { preserveScroll: true, onError: (e) => toast.error(e.avatar) },
                                    );
                            }}
                        />
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="pn">{t.common.fullName}</Label>
                        <Input
                            id="pn"
                            required
                            value={name}
                            onChange={(e) => form.setData('name', e.target.value)}
                            aria-invalid={!!form.errors.name}
                        />
                        {form.errors.name && <p className="text-xs text-destructive">{form.errors.name}</p>}
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="pt">{t.people.jobTitle}</Label>
                        <Input id="pt" value={title} onChange={(e) => form.setData('title', e.target.value)} />
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="ps">{t.common.status}</Label>
                        <Input
                            id="ps"
                            placeholder={t.people.statusExample}
                            value={status}
                            onChange={(e) => form.setData('status', e.target.value)}
                        />
                        <div className="flex flex-wrap gap-1.5">
                            {SHORTCUTS.map((x) => (
                                <Button
                                    key={x}
                                    type="button"
                                    size="xs"
                                    variant="outline"
                                    onClick={() => form.setData('status', x)}
                                >
                                    {x}
                                </Button>
                            ))}
                        </div>
                    </div>
                    <div className="space-y-1.5">
                        <Label>{t.common.email}</Label>
                        <p className="text-muted-foreground">{t.people.setByAdmin(profile.email)}</p>
                    </div>
                    <Button type="submit" disabled={form.processing} className="max-md:w-full">
                        {t.people.saveProfile}
                    </Button>
                </form>
            </div>
        </>
    );
}

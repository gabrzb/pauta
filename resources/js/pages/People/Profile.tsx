import { useRef } from 'react';
import { Link, router, useForm } from '@inertiajs/react';
import { toast } from 'sonner';
import { LogOut, Settings } from 'lucide-react';
import { Avatar, PageHeader } from '@/components/chat';
import { PersonalLinks } from '@/components/shell';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { initials, useWorkspace } from '@/lib/workspace';

interface Props {
    profile: { name: string; email: string; title: string; status: string; avatar: string };
}

const SHORTCUTS = ['Em reunião', 'Foco até 15h', 'Almoçando', 'De férias'];

export default function Profile({ profile }: Props) {
    const { ws, workspace, me } = useWorkspace();
    const photo = useRef<HTMLInputElement>(null);
    const form = useForm({ name: profile.name, title: profile.title, status: profile.status });
    const { name, title, status } = form.data;
    return (
        <>
            <PageHeader title="Seu perfil" sub={`Visível para todos em ${workspace.name}`} />
            <div className="flex-1 overflow-y-auto">
                {/* A phone has no sidebar: what it holds is reached from here. */}
                <nav aria-label="Você" className="flex flex-col border-b p-2 md:hidden">
                    <PersonalLinks />
                    <Link
                        href={`/w/${ws}/preferences`}
                        className="flex h-11 items-center gap-2.5 rounded-md px-2.5 text-base text-muted-foreground outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring"
                    >
                        <Settings className="size-5" aria-hidden />
                        Preferências
                    </Link>
                    <button
                        type="button"
                        onClick={() => router.post('/logout')}
                        className="flex h-11 items-center gap-2.5 rounded-md px-2.5 text-base text-muted-foreground outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring"
                    >
                        <LogOut className="size-5" aria-hidden />
                        Sair
                    </button>
                </nav>
                <form
                    className="space-y-5 p-6 md:max-w-xl"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.patch(`/w/${ws}/profile`, { preserveScroll: true });
                    }}
                >
                    <div className="flex items-center gap-4">
                        <Avatar
                            user={{
                                id: me.id,
                                avatar: profile.avatar,
                                name,
                                initials: initials(name),
                                title,
                                email: profile.email,
                                presence: 'online',
                                lastSeen: '',
                            }}
                            size={72}
                            className="text-2xl"
                        />
                        <Button type="button" variant="outline" size="sm" onClick={() => photo.current?.click()}>
                            Trocar foto
                        </Button>
                        <input
                            ref={photo}
                            type="file"
                            accept="image/jpeg,image/png,image/gif"
                            hidden
                            aria-label="Foto de perfil"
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
                        <Label htmlFor="pn">Nome completo</Label>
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
                        <Label htmlFor="pt">Cargo</Label>
                        <Input id="pt" value={title} onChange={(e) => form.setData('title', e.target.value)} />
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="ps">Status</Label>
                        <Input
                            id="ps"
                            placeholder="Ex.: Em reunião até 15h"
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
                        <Label>E-mail</Label>
                        <p className="text-muted-foreground">{profile.email} · definido pelo administrador</p>
                    </div>
                    <Button type="submit" disabled={form.processing}>
                        Salvar perfil
                    </Button>
                </form>
            </div>
        </>
    );
}

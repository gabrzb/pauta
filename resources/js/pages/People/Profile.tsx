import { useForm } from '@inertiajs/react';
import { Avatar, PageHeader } from '@/components/chat';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { initials, useWorkspace } from '@/lib/workspace';

interface Props {
    profile: { name: string; email: string; title: string; status: string };
}

const SHORTCUTS = ['Em reunião', 'Foco até 15h', 'Almoçando', 'De férias'];

export default function Profile({ profile }: Props) {
    const { ws, workspace } = useWorkspace();
    const form = useForm({ name: profile.name, title: profile.title, status: profile.status });
    const { name, title, status } = form.data;
    return (
        <>
            <PageHeader title="Seu perfil" sub={`Visível para todos em ${workspace.name}`} />
            <form
                className="flex-1 space-y-5 overflow-y-auto p-6 md:max-w-xl"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.patch(`/w/${ws}/profile`, { preserveScroll: true });
                }}
            >
                {/* shortcut: the photo arrives in Task 9, with the "Trocar foto" button. */}
                <Avatar
                    user={{
                        id: '',
                        name,
                        initials: initials(name),
                        color: '#78716C',
                        title,
                        email: profile.email,
                        presence: 'online',
                        lastSeen: '',
                    }}
                    size={72}
                    className="text-2xl"
                />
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
        </>
    );
}

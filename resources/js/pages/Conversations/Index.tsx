import { useState } from 'react';
import { Link, router, useForm } from '@inertiajs/react';
import { Hash, Lock, MessageSquareReply, Plus, Search } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { cn } from '@/lib/utils';
import { useWorkspace } from '@/lib/workspace';

function CreateChannel() {
    const s = useWorkspace();
    const [open, setOpen] = useState(false);
    const form = useForm({ name: '', description: '', private: false });
    const { name } = form.data;
    const taken = [...s.convs, ...s.others].some((c) => c.kind === 'canal' && c.name === name);
    const valid = /^[a-z0-9-]{2,40}$/.test(name) && !taken;
    const error = form.errors.name ?? (taken ? 'Já existe um canal com esse nome.' : undefined);
    return (
        <Dialog
            open={open}
            onOpenChange={(v) => {
                setOpen(v);
                if (!v) form.reset();
            }}
        >
            <DialogTrigger render={<Button size="sm" />}>
                <Plus />
                Criar canal
            </DialogTrigger>
            <DialogContent className="sm:max-w-md">
                <form
                    className="space-y-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        if (valid) form.post(`/w/${s.ws}/channels`, { onSuccess: () => setOpen(false) });
                    }}
                >
                    <DialogHeader>
                        <DialogTitle>Criar canal</DialogTitle>
                        <DialogDescription>Canais organizam conversas por assunto, time ou projeto.</DialogDescription>
                    </DialogHeader>
                    <div className="space-y-1.5">
                        <Label htmlFor="cn">Nome</Label>
                        <div className="relative">
                            <Hash className="absolute top-2 left-2.5 size-4 text-muted-foreground" />
                            <Input
                                id="cn"
                                autoFocus
                                className="pl-8"
                                placeholder="ex.: lancamento-3-9"
                                value={name}
                                onChange={(e) => form.setData('name', e.target.value.toLowerCase().replace(/\s/g, '-'))}
                                aria-invalid={!!name && (!valid || !!error)}
                            />
                        </div>
                        <p
                            className={cn(
                                'text-xs',
                                name && (!valid || error) ? 'text-destructive' : 'text-muted-foreground',
                            )}
                        >
                            {error ?? 'Minúsculas, números e hífen.'}
                        </p>
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="cd">
                            Descrição <span className="font-normal text-muted-foreground">(opcional)</span>
                        </Label>
                        <Textarea
                            id="cd"
                            value={form.data.description}
                            onChange={(e) => form.setData('description', e.target.value)}
                        />
                    </div>
                    <label className="flex items-center justify-between gap-4">
                        <span>
                            <span className="flex items-center gap-1.5 font-semibold">
                                <Lock className="size-3.5" />
                                Privado
                            </span>
                            <span className="text-xs text-muted-foreground">
                                Só quem for convidado vê e encontra o canal.
                            </span>
                        </span>
                        <Switch checked={form.data.private} onCheckedChange={(v) => form.setData('private', v)} />
                    </label>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" disabled={!valid || form.processing}>
                            Criar
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}

export default function Browse() {
    const s = useWorkspace();
    const [q, setQ] = useState('');
    const all = [...s.convs.filter((c) => c.kind === 'canal'), ...s.others].filter((c) =>
        c.name.includes(q.toLowerCase()),
    );
    return (
        <>
            <PageHeader title="Canais" sub={`${all.length} canais`}>
                {s.can('create_channels') && <CreateChannel />}
            </PageHeader>
            <div className="border-b p-4">
                <div className="relative max-w-md">
                    <Search className="absolute top-2 left-2.5 size-4 text-muted-foreground" />
                    <Input
                        aria-label="Buscar canais"
                        placeholder="Buscar canais"
                        className="pl-8"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                    />
                </div>
            </div>
            <ul className="flex-1 overflow-y-auto">
                {all.map((c) => {
                    const joined = s.convs.includes(c);
                    return (
                        <li key={c.id} className="flex items-center gap-3 border-b px-4 py-3">
                            <div className="min-w-0 flex-1">
                                <Link
                                    href={`/w/${s.ws}/c/${c.id}`}
                                    className="flex items-center gap-1 font-semibold hover:underline"
                                >
                                    {c.private ? <Lock className="size-3.5" /> : <Hash className="size-3.5" />}
                                    {c.name}
                                </Link>
                                <p className="truncate text-xs text-muted-foreground">
                                    {joined && <span className="font-semibold text-success">Participando · </span>}
                                    {c.members.length} membros · {c.topic}
                                </p>
                            </div>
                            {joined ? (
                                <Button size="sm" variant="outline" render={<Link href={`/w/${s.ws}/c/${c.id}`} />}>
                                    <MessageSquareReply />
                                    Abrir
                                </Button>
                            ) : (
                                <Button size="sm" onClick={() => router.post(`/w/${s.ws}/c/${c.id}/members`)}>
                                    Entrar
                                </Button>
                            )}
                        </li>
                    );
                })}
                {!all.length && (
                    <li>
                        <EmptyState
                            icon={Hash}
                            title="Nenhum canal"
                            action={s.can('create_channels') && <CreateChannel />}
                        >
                            Não há canal com “{q}”. Crie um.
                        </EmptyState>
                    </li>
                )}
            </ul>
        </>
    );
}

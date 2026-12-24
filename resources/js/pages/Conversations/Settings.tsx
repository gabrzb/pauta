import { Link, router, useForm } from '@inertiajs/react';
import { ArrowLeft, LogOut, Trash2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { isChannelName, useWorkspace } from '@/lib/workspace';
import type { Conversation } from '@/types';

export default function Settings({ conversation: c }: { conversation: Conversation }) {
    const s = useWorkspace();
    const base = `/w/${s.ws}/c/${c.id}`;
    const form = useForm({ name: c.name, topic: c.topic ?? '', description: c.description ?? '' });
    const valid = isChannelName(form.data.name);
    const nameError =
        form.errors.name ?? (valid ? undefined : 'Letras minúsculas, números e hífen, de 2 a 40 caracteres.');
    return (
        <>
            <header className="flex h-13 max-md:h-14 shrink-0 items-center gap-2 border-b px-2 md:px-4">
                <Button variant="ghost" size="icon-sm" aria-label="Voltar ao canal" render={<Link href={base} />}>
                    <ArrowLeft />
                </Button>
                <h1 className="font-bold">Configurar #{c.name}</h1>
            </header>
            <form
                className="max-w-xl flex-1 space-y-5 overflow-y-auto p-4 md:p-6"
                onSubmit={(e) => {
                    e.preventDefault();
                    if (valid) form.put(base, { preserveScroll: true });
                }}
            >
                <div className="space-y-1.5">
                    <Label htmlFor="nome">Nome</Label>
                    <Input
                        id="nome"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value.toLowerCase().replace(/\s/g, '-'))}
                        aria-invalid={!!nameError}
                        aria-describedby="nome-ajuda"
                    />
                    <p
                        id="nome-ajuda"
                        className={nameError ? 'text-xs text-destructive' : 'text-xs text-muted-foreground'}
                    >
                        {nameError ?? 'Letras minúsculas, números e hífen, de 2 a 40 caracteres.'}
                    </p>
                </div>
                <div className="space-y-1.5">
                    <Label htmlFor="topico">Tópico</Label>
                    <Input
                        id="topico"
                        value={form.data.topic}
                        onChange={(e) => form.setData('topic', e.target.value)}
                    />
                </div>
                <div className="space-y-1.5">
                    <Label htmlFor="desc">Descrição</Label>
                    <Textarea
                        id="desc"
                        value={form.data.description}
                        onChange={(e) => form.setData('description', e.target.value)}
                    />
                </div>
                <label className="flex items-center justify-between gap-4 rounded-lg border p-3">
                    <span>
                        <span className="block font-semibold">Silenciar canal</span>
                        <span className="text-xs text-muted-foreground">
                            Sem contagem de não lidas. Menções a você continuam chegando.
                        </span>
                    </span>
                    <Switch
                        checked={!!c.muted}
                        onCheckedChange={(v) =>
                            v
                                ? router.post(`${base}/mute`, {}, { preserveScroll: true })
                                : router.delete(`${base}/mute`, { preserveScroll: true })
                        }
                    />
                </label>
                <Button type="submit" disabled={form.processing}>
                    Salvar alterações
                </Button>
                <div className="space-y-3 border-t pt-5">
                    <h2 className="font-semibold">Sair ou arquivar</h2>
                    <div className="flex flex-wrap gap-2">
                        <AlertDialog>
                            <AlertDialogTrigger render={<Button variant="destructive" type="button" />}>
                                <LogOut />
                                Sair do canal
                            </AlertDialogTrigger>
                            <AlertDialogContent>
                                <AlertDialogHeader>
                                    <AlertDialogTitle>Sair de #{c.name}?</AlertDialogTitle>
                                    <AlertDialogDescription>
                                        {c.private
                                            ? 'É um canal privado: para voltar, alguém de dentro precisa te adicionar.'
                                            : 'Você pode voltar a qualquer momento pelo Explorar canais.'}
                                    </AlertDialogDescription>
                                </AlertDialogHeader>
                                <AlertDialogFooter>
                                    <AlertDialogCancel>Cancelar</AlertDialogCancel>
                                    <AlertDialogAction
                                        variant="destructive"
                                        onClick={() => router.delete(`${base}/members`)}
                                    >
                                        <LogOut />
                                        Sair
                                    </AlertDialogAction>
                                </AlertDialogFooter>
                            </AlertDialogContent>
                        </AlertDialog>
                        <AlertDialog>
                            <AlertDialogTrigger
                                render={
                                    <Button
                                        variant="destructive"
                                        type="button"
                                        disabled={c.createdBy !== s.me.id && !s.isAdmin}
                                    />
                                }
                            >
                                <Trash2 />
                                Arquivar canal
                            </AlertDialogTrigger>
                            <AlertDialogContent>
                                <AlertDialogHeader>
                                    <AlertDialogTitle>Arquivar #{c.name}?</AlertDialogTitle>
                                    <AlertDialogDescription>
                                        Ninguém poderá enviar mensagens. O histórico continua na busca e pode ser
                                        restaurado por um administrador.
                                    </AlertDialogDescription>
                                </AlertDialogHeader>
                                <AlertDialogFooter>
                                    <AlertDialogCancel>Cancelar</AlertDialogCancel>
                                    <AlertDialogAction
                                        variant="destructive"
                                        onClick={() => router.post(`${base}/archive`)}
                                    >
                                        <Trash2 />
                                        Arquivar
                                    </AlertDialogAction>
                                </AlertDialogFooter>
                            </AlertDialogContent>
                        </AlertDialog>
                    </div>
                </div>
            </form>
        </>
    );
}

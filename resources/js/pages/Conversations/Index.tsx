import { useState } from 'react';
import { Link, router } from '@inertiajs/react';
import { Hash, Lock, Plus, Search } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';
import { CreateChannel } from '@/components/channels';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { useWorkspace } from '@/lib/workspace';

export default function Browse() {
    const s = useWorkspace();
    const [q, setQ] = useState('');
    const all = [...s.convs.filter((c) => c.kind === 'canal'), ...s.others].filter((c) =>
        c.name.includes(q.toLowerCase()),
    );
    return (
        <>
            <PageHeader title="Canais" sub={`${all.length} canais`}>
                {s.can('create_channels') && (
                    <CreateChannel trigger={<Button size="sm" />}>
                        <Plus />
                        Criar canal
                    </CreateChannel>
                )}
            </PageHeader>
            <div className="border-b p-4">
                <div className="relative max-w-md">
                    <Search className="absolute top-1/2 left-2.5 -translate-y-1/2 size-4 text-muted-foreground" />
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
                        <li
                            key={c.id}
                            className="relative flex items-center gap-3 border-b px-4 py-3 hover:bg-accent/60"
                        >
                            <div className="min-w-0 flex-1">
                                <Link
                                    href={`/w/${s.ws}/c/${c.id}`}
                                    className="flex items-center gap-1 font-semibold outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset"
                                >
                                    {c.private ? <Lock className="size-3.5" /> : <Hash className="size-3.5" />}
                                    {c.name}
                                </Link>
                                <p className="truncate text-xs text-muted-foreground">
                                    {joined && <span className="font-semibold text-success">Participando · </span>}
                                    {c.members.length} {c.members.length === 1 ? 'membro' : 'membros'}
                                    {c.topic && ` · ${c.topic}`}
                                </p>
                            </div>
                            {!joined && (
                                <Button
                                    size="sm"
                                    className="relative"
                                    onClick={() => router.post(`/w/${s.ws}/c/${c.id}/members`)}
                                >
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
                            action={
                                s.can('create_channels') && (
                                    <CreateChannel trigger={<Button size="sm" />}>
                                        <Plus />
                                        Criar canal
                                    </CreateChannel>
                                )
                            }
                        >
                            Não há canal com “{q}”. Crie um.
                        </EmptyState>
                    </li>
                )}
            </ul>
        </>
    );
}

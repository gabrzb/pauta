import { useState } from 'react';
import { Search, Users } from 'lucide-react';
import { Avatar, EmptyState, PageHeader, PresenceDot } from '@/components/chat';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { openDm, usePanel, useWorkspace } from '@/lib/workspace';

/** The server sends the people this person may find as "members", so the profile panel knows them too. */
export default function People({ directory }: { directory: boolean }) {
    const s = useWorkspace();
    const [q, setQ] = useState('');
    const [, openPanel] = usePanel();
    const list = s.members.filter((u) => `${u.name} ${u.title}`.toLowerCase().includes(q.toLowerCase()));
    return (
        <>
            <PageHeader
                title="Pessoas"
                sub={directory ? `${s.members.length} pessoas em ${s.workspace.name}` : 'Pessoas dos seus canais'}
            >
                <div className="relative w-56">
                    <Search className="absolute top-2 left-2.5 size-4 text-muted-foreground" />
                    <Input
                        aria-label="Buscar pessoas"
                        placeholder="Nome ou cargo"
                        className="pl-8"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                    />
                </div>
            </PageHeader>
            <ul className="grid flex-1 content-start gap-3 overflow-y-auto p-4 sm:grid-cols-2 xl:grid-cols-3">
                {list.map((u) => (
                    <li key={u.id} className="flex gap-3 rounded-lg border bg-card p-3">
                        <Avatar user={u} size={44} />
                        <div className="min-w-0 flex-1">
                            <p className="flex items-center gap-1.5 font-semibold">
                                <PresenceDot presence={u.presence} />
                                {u.name}
                                {u.role === 'guest' && (
                                    <span className="rounded border px-1 text-[10px] text-muted-foreground">
                                        Convidado
                                    </span>
                                )}
                            </p>
                            <p className="truncate text-xs text-muted-foreground">{u.title}</p>
                            <div className="mt-2 flex gap-1.5">
                                {u.id !== s.me.id && (
                                    <Button size="xs" variant="outline" onClick={() => openDm(s.ws, u.id)}>
                                        Mensagem
                                    </Button>
                                )}
                                <Button size="xs" variant="ghost" onClick={() => openPanel(`perfil:${u.id}`)}>
                                    Perfil
                                </Button>
                            </div>
                        </div>
                    </li>
                ))}
                {!list.length && (
                    <li className="col-span-full">
                        <EmptyState icon={Users} title="Ninguém encontrado">
                            Ninguém com “{q}” no nome ou cargo.
                        </EmptyState>
                    </li>
                )}
            </ul>
        </>
    );
}

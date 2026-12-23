import { useState } from 'react';
import { MessageCircle, Search, Users } from 'lucide-react';
import { Avatar, EmptyState, PageHeader, PresenceDot } from '@/components/chat';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { openDm, usePanel, useWorkspace } from '@/lib/workspace';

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
                <div className="relative w-56 max-md:mb-1.5 max-md:w-full">
                    <Search className="absolute top-1/2 left-2.5 -translate-y-1/2 size-4 text-muted-foreground" />
                    <Input
                        aria-label="Buscar pessoas"
                        placeholder="Nome ou cargo"
                        className="pl-8"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                    />
                </div>
            </PageHeader>
            <ul className="grid flex-1 content-start overflow-y-auto md:gap-3 md:p-4 sm:grid-cols-2 xl:grid-cols-3">
                {list.map((u) => (
                    <li
                        key={u.id}
                        className="flex gap-3 px-4 py-3 max-md:border-b md:rounded-lg md:border md:bg-card md:p-3"
                    >
                        <Avatar user={u} size={44} />
                        <div className="min-w-0 flex-1 max-md:flex max-md:items-center max-md:gap-2">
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
                            </div>
                            <div className="flex gap-1.5 max-md:-mr-3 md:mt-2">
                                {u.id !== s.me.id && (
                                    <Button size="xs" variant="outline" onClick={() => openDm(s.ws, u.id)}>
                                        <MessageCircle className="md:hidden" />
                                        <span className="max-md:sr-only">Mensagem</span>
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

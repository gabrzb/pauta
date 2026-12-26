import { useState } from 'react';
import { MessageCircle, Users } from 'lucide-react';
import { Avatar, PresenceDot } from '@/components/avatar';
import { EmptyState, PageHeader } from '@/components/page';
import { Button } from '@/components/ui/button';
import { openDm, usePanel, useWorkspace } from '@/lib/workspace';
import { SearchInput } from '@/components/search-input';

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
                <SearchInput
                    label="Buscar pessoas"
                    placeholder="Nome ou cargo"
                    className="w-56 max-md:mb-1.5 max-md:w-full"
                    value={q}
                    onChange={setQ}
                />
            </PageHeader>
            <ul className="grid flex-1 grid-cols-1 content-start overflow-y-auto sm:grid-cols-[repeat(auto-fill,minmax(15.5rem,1fr))] md:gap-3 md:p-4">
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
                                <Button size="xs" variant="ghost" onClick={() => openPanel(`profile:${u.id}`)}>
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

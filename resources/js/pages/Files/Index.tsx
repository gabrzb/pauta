import { useState } from 'react';
import { Paperclip, Search } from 'lucide-react';
import { AttachmentCard, EmptyState, PageHeader, when } from '@/components/chat';
import { Input } from '@/components/ui/input';
import { useWorkspace } from '@/lib/workspace';
import type { Attachment } from '@/types';

interface Props {
    files: (Attachment & { userId: string; convId: string; ts: string })[];
}

export default function Page({ files }: Props) {
    const s = useWorkspace();
    const [q, setQ] = useState('');
    const list = files.filter((f) => f.name.toLowerCase().includes(q.toLowerCase()));
    return (
        <>
            <PageHeader title="Arquivos" sub={`${list.length} arquivos compartilhados`}>
                <div className="relative w-56 max-md:mb-1.5 max-md:w-full">
                    <Search className="absolute top-1/2 left-2.5 -translate-y-1/2 size-4 text-muted-foreground" />
                    <Input
                        aria-label="Filtrar arquivos"
                        placeholder="Filtrar por nome"
                        className="pl-8"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                    />
                </div>
            </PageHeader>
            {list.length ? (
                <ul className="grid flex-1 content-start gap-x-4 overflow-y-auto p-4 sm:grid-cols-2 xl:grid-cols-3">
                    {list.map((f) => {
                        const c = s.conv(f.convId);
                        return (
                            <li key={f.id}>
                                <AttachmentCard a={f} by={f} />
                                <p className="mt-1 mb-2 text-xs text-muted-foreground">
                                    {s.user(f.userId).name} em {c?.kind === 'canal' ? '#' : ''}
                                    {c?.name} · {when(f.ts)}
                                </p>
                            </li>
                        );
                    })}
                </ul>
            ) : (
                <EmptyState icon={Paperclip} title="Nenhum arquivo">
                    {q ? `Nenhum nome contém “${q}”.` : 'Os arquivos enviados nas conversas aparecem aqui.'}
                </EmptyState>
            )}
        </>
    );
}

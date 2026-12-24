import { useState } from 'react';
import { Paperclip } from 'lucide-react';
import { AttachmentCard } from '@/components/attachments';
import { EmptyState, PageHeader } from '@/components/page';
import { when } from '@/lib/dates';
import { convLabel, useWorkspace } from '@/lib/workspace';
import type { Attachment } from '@/types';
import { SearchInput } from '@/components/search-input';

interface Props {
    files: (Attachment & { userId: string; convId: string; ts: string })[];
}

export default function Page({ files }: Props) {
    const s = useWorkspace();
    const [q, setQ] = useState('');
    const list = files.filter((f) => f.name.toLowerCase().includes(q.toLowerCase()));
    return (
        <>
            <PageHeader
                title="Arquivos"
                sub={`${list.length} ${list.length === 1 ? 'arquivo compartilhado' : 'arquivos compartilhados'}`}
            >
                <SearchInput
                    label="Filtrar arquivos"
                    placeholder="Filtrar por nome"
                    className="w-56 max-md:mb-1.5 max-md:w-full"
                    value={q}
                    onChange={setQ}
                />
            </PageHeader>
            {list.length ? (
                <ul className="grid flex-1 content-start gap-x-4 overflow-y-auto p-4 sm:grid-cols-2 xl:grid-cols-3">
                    {list.map((f) => {
                        const c = s.conv(f.convId);
                        return (
                            <li key={f.id} className="min-w-0">
                                <AttachmentCard a={f} by={f} />
                                <p className="mt-1 mb-2 text-xs text-muted-foreground">
                                    {s.user(f.userId).name} em {c && convLabel(c)} · {when(f.ts)}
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

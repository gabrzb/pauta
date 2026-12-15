import { Link, router } from '@inertiajs/react';
import { PencilLine, Trash2 } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';
import { Button } from '@/components/ui/button';
import { useWorkspace } from '@/lib/workspace';

interface Draft {
    key: string;
    convId: string;
    parentId?: string;
    text: string;
}

export default function Drafts({ items }: { items: Draft[] }) {
    const s = useWorkspace();
    const discard = (d: Draft) =>
        router.post(
            `/w/${s.ws}/drafts`,
            { conversation_id: Number(d.convId), parent_id: d.parentId ? Number(d.parentId) : null, body: '' },
            { preserveScroll: true },
        );
    return (
        <>
            <PageHeader title="Rascunhos" sub="Salvos automaticamente enquanto você escreve" />
            {items.length ? (
                <ul className="flex-1 overflow-y-auto">
                    {items.map((d) => {
                        const c = s.conv(d.convId);
                        return (
                            <li key={d.key} className="flex items-start gap-3 border-b px-4 py-3">
                                <PencilLine className="mt-1 size-4 text-muted-foreground" />
                                <Link
                                    href={`/w/${s.ws}/c/${d.convId}${d.parentId ? `?painel=thread:${d.parentId}` : ''}`}
                                    className="min-w-0 flex-1 outline-none focus-visible:underline"
                                >
                                    <p className="text-xs text-muted-foreground">
                                        {d.parentId ? 'Thread em ' : ''}
                                        {c?.kind === 'canal' ? `#${c.name}` : c?.name}
                                    </p>
                                    <p className="truncate">{d.text}</p>
                                </Link>
                                <Button variant="destructive" size="sm" onClick={() => discard(d)}>
                                    <Trash2 />
                                    Descartar
                                </Button>
                            </li>
                        );
                    })}
                </ul>
            ) : (
                <EmptyState icon={PencilLine} title="Sem rascunhos">
                    Mensagens que você começar e não enviar ficam guardadas aqui.
                </EmptyState>
            )}
        </>
    );
}

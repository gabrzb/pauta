import { Bookmark } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';
import { MessageCard } from '@/components/lists';
import type { Message } from '@/types';

export default function Saved({ items }: { items: Message[] }) {
    return (
        <>
            <PageHeader title="Itens salvos" sub={`${items.length} ${items.length === 1 ? 'item' : 'itens'}`} />
            {items.length ? (
                <ul className="flex-1 overflow-y-auto">
                    {items.map((m) => (
                        <MessageCard key={m.id} m={m} />
                    ))}
                </ul>
            ) : (
                <EmptyState icon={Bookmark} title="Nada salvo ainda">
                    <span className="md:hidden">Segure uma mensagem e toque em Salvar para guardá-la aqui.</span>
                    <span className="max-md:hidden">
                        Passe o mouse numa mensagem e use o marcador (ou a tecla S) para guardá-la aqui.
                    </span>
                </EmptyState>
            )}
        </>
    );
}

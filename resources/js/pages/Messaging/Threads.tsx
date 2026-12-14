import { MessagesSquare } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';
import { MessageCard } from '@/components/lists';
import type { Message } from '@/types';

export default function Threads({ items }: { items: (Message & { replies: number })[] }) {
    return (
        <>
            <PageHeader title="Threads" sub="Conversas que você começou ou respondeu" />
            {items.length ? (
                <ul className="flex-1 overflow-y-auto">
                    {items.map((m) => (
                        <MessageCard
                            key={m.id}
                            m={{ ...m, parentId: m.id }}
                            note={`${m.replies} ${m.replies === 1 ? 'resposta' : 'respostas'}`}
                        />
                    ))}
                </ul>
            ) : (
                <EmptyState icon={MessagesSquare} title="Nenhuma thread">
                    Responda uma mensagem com R para começar uma thread.
                </EmptyState>
            )}
        </>
    );
}

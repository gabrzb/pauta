import { MessagesSquare } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Threads" sub="Conversas que você começou ou respondeu" />
            <EmptyState icon={MessagesSquare} title="Nenhuma thread">
                Responda uma mensagem com R para começar uma thread.
            </EmptyState>
        </>
    );
}

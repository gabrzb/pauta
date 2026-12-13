import { MessageCircle } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Mensagens diretas" />
            <EmptyState icon={MessageCircle} title="Nenhuma conversa">
                Suas mensagens diretas aparecem aqui.
            </EmptyState>
        </>
    );
}

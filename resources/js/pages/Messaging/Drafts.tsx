import { PencilLine } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Rascunhos" sub="Salvos automaticamente enquanto você escreve" />
            <EmptyState icon={PencilLine} title="Sem rascunhos">
                Mensagens que você começar e não enviar ficam guardadas aqui.
            </EmptyState>
        </>
    );
}

import { Users } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Membros" />
            <EmptyState icon={Users} title="Nenhum membro">
                As pessoas do workspace aparecem aqui.
            </EmptyState>
        </>
    );
}

import { UsersRound } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Grupo" />
            <EmptyState icon={UsersRound} title="Grupo não encontrado">
                Ele pode ter sido excluído.
            </EmptyState>
        </>
    );
}

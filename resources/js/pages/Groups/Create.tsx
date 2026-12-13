import { UsersRound } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Novo grupo" />
            <EmptyState icon={UsersRound} title="Criação indisponível">
                A criação de grupos ainda não está disponível.
            </EmptyState>
        </>
    );
}

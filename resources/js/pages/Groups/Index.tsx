import { UsersRound } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader
                title="Grupos"
                sub="Agrupe pessoas por equipe, turno ou unidade. Um grupo entra nos canais dele automaticamente e pode ser mencionado com @."
            />
            <EmptyState icon={UsersRound} title="Nenhum grupo encontrado">
                Ajuste o filtro ou crie um grupo novo.
            </EmptyState>
        </>
    );
}

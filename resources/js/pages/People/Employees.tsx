import { HardHat } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader
                title="Funcionários"
                sub="Pessoas com perfil Só mensagens. Entram com código de acesso, sem precisar de e-mail corporativo."
            />
            <EmptyState icon={HardHat} title="Nenhum funcionário">
                Os funcionários adicionados aparecem aqui.
            </EmptyState>
        </>
    );
}

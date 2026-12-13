import { ShieldCheck } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader
                title="Perfis de acesso"
                sub="Cada pessoa tem um perfil, definido pelo grupo ou individualmente."
            />
            <EmptyState icon={ShieldCheck} title="Perfis indisponíveis">
                A edição dos perfis ainda não está disponível.
            </EmptyState>
        </>
    );
}

import { User } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Seu perfil" />
            <EmptyState icon={User} title="Perfil indisponível">
                A edição do perfil ainda não está disponível.
            </EmptyState>
        </>
    );
}

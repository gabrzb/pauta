import { Users } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Pessoas" sub="Pessoas dos seus canais" />
            <EmptyState icon={Users} title="Ninguém encontrado">
                Ninguém por aqui ainda.
            </EmptyState>
        </>
    );
}

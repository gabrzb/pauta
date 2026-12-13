import { Hash } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Canais" sub="0 canais" />
            <EmptyState icon={Hash} title="Nenhum canal">
                Quando houver canais públicos, eles aparecem aqui.
            </EmptyState>
        </>
    );
}

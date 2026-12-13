import { Settings } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Preferências" sub="Valem só para você" />
            <EmptyState icon={Settings} title="Preferências indisponíveis">
                As preferências ainda não podem ser alteradas.
            </EmptyState>
        </>
    );
}

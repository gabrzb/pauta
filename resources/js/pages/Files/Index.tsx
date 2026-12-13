import { Paperclip } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Arquivos" sub="0 arquivos compartilhados" />
            <EmptyState icon={Paperclip} title="Nenhum arquivo">
                Os arquivos enviados nas conversas aparecem aqui.
            </EmptyState>
        </>
    );
}

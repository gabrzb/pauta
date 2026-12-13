import { AtSign } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Atividade" sub="Menções e respostas às suas threads" />
            <EmptyState icon={AtSign} title="Tudo em dia">
                Quando alguém te mencionar ou responder uma thread sua, aparece aqui.
            </EmptyState>
        </>
    );
}

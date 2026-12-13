import { Bookmark } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';

export default function Page() {
    return (
        <>
            <PageHeader title="Itens salvos" sub="0 itens" />
            <EmptyState icon={Bookmark} title="Nada salvo ainda">
                Passe o mouse numa mensagem e use o marcador (ou a tecla S) para guardá-la aqui.
            </EmptyState>
        </>
    );
}

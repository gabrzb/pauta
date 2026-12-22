import { MessagesSquare } from 'lucide-react';
import { EmptyState } from '@/components/chat';

/** The list itself is the Shell's, in the sidebar's place; on a phone it is the whole page. */
export default function Dms() {
    return (
        <EmptyState icon={MessagesSquare} title="Mensagens diretas">
            Escolha uma conversa na lista ao lado.
        </EmptyState>
    );
}

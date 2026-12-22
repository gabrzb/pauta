import { MessagesSquare } from 'lucide-react';
import { EmptyState } from '@/components/chat';

export default function Dms() {
    return (
        <EmptyState icon={MessagesSquare} title="Mensagens diretas">
            Escolha uma conversa na lista ao lado.
        </EmptyState>
    );
}

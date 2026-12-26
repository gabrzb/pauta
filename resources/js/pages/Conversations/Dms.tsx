import { MessagesSquare } from 'lucide-react';
import { EmptyState } from '@/components/page';
import { t } from '@/lang';

export default function Dms() {
    return (
        <EmptyState icon={MessagesSquare} title={t.common.directMessages}>
            {t.channels.pickOne}
        </EmptyState>
    );
}

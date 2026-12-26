import { useEffect } from 'react';
import { router } from '@inertiajs/react';
import { Hash } from 'lucide-react';
import { EmptyState } from '@/components/page';
import { isPhone } from '@/lib/utils';
import { lastConversation, useWorkspace } from '@/lib/workspace';

export default function Home() {
    const { ws, convs: mine } = useWorkspace();
    const channels = mine.filter((c) => c.kind === 'channel');
    const convs = channels.length ? channels : mine;
    const last = lastConversation.get(ws);
    const id = (convs.find((c) => c.id === last) ?? convs[0])?.id;
    useEffect(() => {
        if (id && !isPhone()) router.visit(`/w/${ws}/c/${id}`, { replace: true });
    }, [ws, id]);
    return id ? null : (
        <EmptyState icon={Hash} title="Nenhuma conversa ainda">
            Os canais e as mensagens diretas de que você participa aparecem no menu ao lado.
        </EmptyState>
    );
}

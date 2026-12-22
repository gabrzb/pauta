import { useEffect } from 'react';
import { router } from '@inertiajs/react';
import { Hash } from 'lucide-react';
import { EmptyState } from '@/components/chat';
import { lastConversation, useWorkspace } from '@/lib/workspace';

// On a phone the home page is the Shell's sidebar. From md up there's nothing to add to it:
// it opens the last conversation read here, or the first one.
export default function Home() {
    const { ws, convs: mine } = useWorkspace();
    // A DM is on the page of DMs: a workspace opens at one only without channels.
    const channels = mine.filter((c) => c.kind === 'canal');
    const convs = channels.length ? channels : mine;
    const last = lastConversation.get(ws);
    const id = (convs.find((c) => c.id === last) ?? convs[0])?.id;
    useEffect(() => {
        if (id && matchMedia('(min-width: 48rem)').matches) router.visit(`/w/${ws}/c/${id}`, { replace: true });
    }, [ws, id]);
    return id ? null : (
        <EmptyState icon={Hash} title="Nenhuma conversa ainda">
            Os canais e as mensagens diretas de que você participa aparecem no menu ao lado.
        </EmptyState>
    );
}

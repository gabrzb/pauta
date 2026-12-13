import { Link } from '@inertiajs/react';
import { Hash } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { EmptyState } from '@/components/chat';
import { useWorkspace } from '@/lib/workspace';

export default function Show() {
    const { ws } = useWorkspace();
    return (
        <EmptyState
            icon={Hash}
            title="Conversa não encontrada"
            action={<Button render={<Link href={`/w/${ws}/canais`} />}>Explorar canais</Button>}
        >
            O canal pode ter sido arquivado ou você não tem acesso.
        </EmptyState>
    );
}

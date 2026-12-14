import { useState } from 'react';
import { AtSign } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';
import { MessageCard } from '@/components/lists';
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs';
import type { Message } from '@/types';

type Note = Message & { kind: 'mencao' | 'resposta' };

export default function Activity({ items }: { items: Note[] }) {
    const [tab, setTab] = useState('tudo');
    const list = items.filter(
        (m) => tab === 'tudo' || (tab === 'mencoes' ? m.kind === 'mencao' : m.kind === 'resposta'),
    );
    return (
        <>
            <PageHeader title="Atividade" sub="Menções e respostas às suas threads">
                <Tabs value={tab} onValueChange={(v) => setTab(v as string)}>
                    <TabsList>
                        <TabsTrigger value="tudo">Tudo</TabsTrigger>
                        <TabsTrigger value="mencoes">Menções</TabsTrigger>
                        <TabsTrigger value="threads">Threads</TabsTrigger>
                    </TabsList>
                </Tabs>
            </PageHeader>
            {list.length ? (
                <ul className="flex-1 overflow-y-auto">
                    {list.map((m) => (
                        <MessageCard key={m.id} m={m} note={m.kind === 'mencao' ? 'Menção' : 'Resposta em thread'} />
                    ))}
                </ul>
            ) : (
                <EmptyState icon={AtSign} title="Tudo em dia">
                    Quando alguém te mencionar ou responder uma thread sua, aparece aqui.
                </EmptyState>
            )}
        </>
    );
}

import { router, usePage } from '@inertiajs/react';
import { AtSign, CheckCheck } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/chat';
import { NoteRow, readMentions } from '@/components/mentions';
import { Button } from '@/components/ui/button';
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useWorkspace } from '@/lib/workspace';
import type { Note } from '@/types';

export default function Activity({ items }: { items: Note[] }) {
    const { ws } = useWorkspace();
    const tab = new URLSearchParams(usePage().url.split('?')[1]).get('tipo') ?? 'tudo';
    return (
        <>
            <PageHeader title="Atividade" sub="Menções e respostas às suas threads, de todos os seus workspaces">
                {items.some((n) => n.new) && (
                    <Button variant="ghost" size="sm" onClick={() => readMentions(ws, items)}>
                        <CheckCheck />
                        <span className="max-md:sr-only">Marcar como lidas</span>
                    </Button>
                )}
                <Tabs
                    value={tab}
                    onValueChange={(v) => router.get(`/w/${ws}/activity`, v === 'tudo' ? {} : { tipo: v as string })}
                >
                    <TabsList>
                        <TabsTrigger value="tudo">Tudo</TabsTrigger>
                        <TabsTrigger value="mencao">Menções</TabsTrigger>
                        <TabsTrigger value="resposta">Threads</TabsTrigger>
                    </TabsList>
                </Tabs>
            </PageHeader>
            {items.length ? (
                <ul className="flex-1 space-y-0.5 overflow-y-auto p-2 max-md:px-1.5">
                    {items.map((n) => (
                        <li key={n.id}>
                            <NoteRow n={n} />
                        </li>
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

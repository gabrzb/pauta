import { router, usePage } from '@inertiajs/react';
import { AtSign, CheckCheck } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/page';
import { NoteRow, readMentions } from '@/components/mentions';
import { Button } from '@/components/ui/button';
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useWorkspace } from '@/lib/workspace';
import type { Note } from '@/types';
import { t } from '@/lang';

export default function Activity({ items }: { items: Note[] }) {
    const { ws } = useWorkspace();
    const tab = new URLSearchParams(usePage().url.split('?')[1]).get('type') ?? 'all';
    return (
        <>
            <PageHeader title={t.common.activity} sub={t.chat.activitySub}>
                {items.some((n) => n.new) && (
                    <Button variant="ghost" size="sm" onClick={() => readMentions(ws, items)}>
                        <CheckCheck />
                        <span className="max-md:sr-only">{t.chat.markRead}</span>
                    </Button>
                )}
                <Tabs
                    value={tab}
                    onValueChange={(v) => router.get(`/w/${ws}/activity`, v === 'all' ? {} : { type: v as string })}
                >
                    <TabsList>
                        <TabsTrigger value="all">{t.chat.all}</TabsTrigger>
                        <TabsTrigger value="mention">{t.common.mentions}</TabsTrigger>
                        <TabsTrigger value="reply">{t.chat.threads}</TabsTrigger>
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
                <EmptyState icon={AtSign} title={t.chat.allCaughtUp}>
                    {t.chat.activityEmpty}
                </EmptyState>
            )}
        </>
    );
}

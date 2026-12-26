import { MessagesSquare } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/page';
import { MessageCard } from '@/components/lists';
import type { Message } from '@/types';
import { t } from '@/lang';

export default function Threads({ items }: { items: (Message & { replies: number })[] }) {
    return (
        <>
            <PageHeader title={t.chat.threads} sub={t.chat.threadsSub} />
            {items.length ? (
                <ul className="flex-1 overflow-y-auto">
                    {items.map((m) => (
                        <MessageCard key={m.id} m={{ ...m, parentId: m.id }} note={t.chat.replies(m.replies ?? 0)} />
                    ))}
                </ul>
            ) : (
                <EmptyState icon={MessagesSquare} title={t.chat.noThreads}>
                    <span className="md:hidden">{t.chat.threadsTouch}</span>
                    <span className="max-md:hidden">{t.chat.threadsMouse}</span>
                </EmptyState>
            )}
        </>
    );
}

import { Bookmark } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/page';
import { MessageCard } from '@/components/lists';
import type { Message } from '@/types';
import { t } from '@/lang';

export default function Saved({ items }: { items: Message[] }) {
    return (
        <>
            <PageHeader title={t.common.savedItems} sub={`${items.length} ${items.length === 1 ? 'item' : 'itens'}`} />
            {items.length ? (
                <ul className="flex-1 overflow-y-auto">
                    {items.map((m) => (
                        <MessageCard key={m.id} m={m} />
                    ))}
                </ul>
            ) : (
                <EmptyState icon={Bookmark} title={t.chat.nothingSaved}>
                    <span className="md:hidden">{t.chat.savedTouch}</span>
                    <span className="max-md:hidden">{t.chat.savedMouse}</span>
                </EmptyState>
            )}
        </>
    );
}

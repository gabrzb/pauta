import { Bookmark } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/page';
import { MessageCard } from '@/components/lists';
import { Pager, type Page } from '@/components/table-tools';
import type { Message } from '@/types';
import { t } from '@/lang';

export default function Saved({ items }: { items: Page<Message> }) {
    return (
        <>
            <PageHeader title={t.common.savedItems} sub={t.chat.items(items.total)} />
            {items.total ? (
                <ul className="flex-1 overflow-y-auto">
                    {items.data.map((m) => (
                        <MessageCard key={m.id} m={m} />
                    ))}
                    <li className="p-4">
                        <Pager page={items} />
                    </li>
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

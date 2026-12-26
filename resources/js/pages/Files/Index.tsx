import { useState } from 'react';
import { Paperclip } from 'lucide-react';
import { AttachmentCard } from '@/components/attachments';
import { EmptyState, PageHeader } from '@/components/page';
import { when } from '@/lib/dates';
import { convLabel, useWorkspace } from '@/lib/workspace';
import type { Attachment } from '@/types';
import { SearchInput } from '@/components/search-input';
import { t } from '@/lang';

interface Props {
    files: (Attachment & { userId: string; convId: string; ts: string })[];
}

export default function Page({ files }: Props) {
    const s = useWorkspace();
    const [q, setQ] = useState('');
    const list = files.filter((f) => f.name.toLowerCase().includes(q.toLowerCase()));
    return (
        <>
            <PageHeader title={t.common.files} sub={t.files.shared(list.length)}>
                <SearchInput
                    label={t.files.filter}
                    placeholder={t.files.filterByName}
                    className="w-56 max-md:mb-1.5 max-md:w-full"
                    value={q}
                    onChange={setQ}
                />
            </PageHeader>
            {list.length ? (
                <ul className="grid flex-1 content-start gap-x-4 overflow-y-auto p-4 sm:grid-cols-2 xl:grid-cols-3">
                    {list.map((f) => {
                        const c = s.conv(f.convId);
                        return (
                            <li key={f.id} className="min-w-0">
                                <AttachmentCard a={f} by={f} />
                                <p className="mt-1 mb-2 text-xs text-muted-foreground">
                                    {s.user(f.userId).name} {t.chat.in} {c && convLabel(c)} · {when(f.ts)}
                                </p>
                            </li>
                        );
                    })}
                </ul>
            ) : (
                <EmptyState icon={Paperclip} title={t.files.none}>
                    {q ? t.files.noneFor(q) : t.files.noneHelp}
                </EmptyState>
            )}
        </>
    );
}

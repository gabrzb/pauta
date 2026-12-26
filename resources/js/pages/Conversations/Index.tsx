import { useState } from 'react';
import { Link, router } from '@inertiajs/react';
import { Hash, Lock, Plus } from 'lucide-react';
import { EmptyState, PageHeader } from '@/components/page';
import { CreateChannel } from '@/components/channels';
import { Button } from '@/components/ui/button';
import { useWorkspace } from '@/lib/workspace';
import { SearchInput } from '@/components/search-input';
import { t } from '@/lang';

export default function Browse() {
    const s = useWorkspace();
    const [q, setQ] = useState('');
    const all = [...s.convs.filter((c) => c.kind === 'channel'), ...s.others].filter((c) =>
        c.name.includes(q.toLowerCase()),
    );
    return (
        <>
            <PageHeader title={t.common.channels} sub={t.common.channelCount(all.length)}>
                {s.can('create_channels') && (
                    <CreateChannel trigger={<Button size="sm" />}>
                        <Plus />
                        {t.common.createChannel}
                    </CreateChannel>
                )}
            </PageHeader>
            <div className="border-b p-4">
                <SearchInput label={t.channels.searchChannels} className="max-w-md" value={q} onChange={setQ} />
            </div>
            <ul className="flex-1 overflow-y-auto">
                {all.map((c) => {
                    const joined = s.convs.includes(c);
                    return (
                        <li
                            key={c.id}
                            className="relative flex items-center gap-3 border-b px-4 py-3 hover:bg-accent/60"
                        >
                            <div className="min-w-0 flex-1">
                                <Link
                                    href={`/w/${s.ws}/c/${c.id}`}
                                    className="flex items-center gap-1 font-semibold outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset"
                                >
                                    {c.private ? <Lock className="size-3.5" /> : <Hash className="size-3.5" />}
                                    {c.name}
                                </Link>
                                <p className="truncate text-xs text-muted-foreground">
                                    {joined && (
                                        <span className="font-semibold text-success">{t.channels.joined} · </span>
                                    )}
                                    {t.common.memberCount(c.members.length)}
                                    {c.topic && ` · ${c.topic}`}
                                </p>
                            </div>
                            {!joined && (
                                <Button
                                    size="sm"
                                    className="relative"
                                    onClick={() => router.post(`/w/${s.ws}/c/${c.id}/members`)}
                                >
                                    {t.channels.join}
                                </Button>
                            )}
                        </li>
                    );
                })}
                {!all.length && (
                    <li>
                        <EmptyState
                            icon={Hash}
                            title={t.channels.none}
                            action={
                                s.can('create_channels') && (
                                    <CreateChannel trigger={<Button size="sm" />}>
                                        <Plus />
                                        {t.common.createChannel}
                                    </CreateChannel>
                                )
                            }
                        >
                            {t.channels.noneFor(q)}
                        </EmptyState>
                    </li>
                )}
            </ul>
        </>
    );
}

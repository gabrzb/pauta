import { useState } from 'react';
import { MessageCircle, Users } from 'lucide-react';
import { Avatar, PresenceDot } from '@/components/avatar';
import { EmptyState, PageHeader } from '@/components/page';
import { Button } from '@/components/ui/button';
import { openDm, usePanel, useWorkspace } from '@/lib/workspace';
import { SearchInput } from '@/components/search-input';
import { t } from '@/lang';

export default function People({ directory }: { directory: boolean }) {
    const s = useWorkspace();
    const [q, setQ] = useState('');
    const [, openPanel] = usePanel();
    const list = s.members.filter((u) => `${u.name} ${u.title}`.toLowerCase().includes(q.toLowerCase()));
    return (
        <>
            <PageHeader
                title={t.common.people}
                sub={directory ? t.people.inWorkspace(s.members.length, s.workspace.name) : t.people.inYourChannels}
            >
                <SearchInput
                    label={t.common.searchPeople}
                    placeholder={t.common.nameOrTitle}
                    className="w-56 max-md:mb-1.5 max-md:w-full"
                    value={q}
                    onChange={setQ}
                />
            </PageHeader>
            <ul className="grid flex-1 grid-cols-1 content-start overflow-y-auto sm:grid-cols-[repeat(auto-fill,minmax(15.5rem,1fr))] md:gap-3 md:p-4">
                {list.map((u) => (
                    <li
                        key={u.id}
                        className="flex gap-3 px-4 py-3 max-md:border-b md:rounded-lg md:border md:bg-card md:p-3"
                    >
                        <Avatar user={u} size={44} />
                        <div className="min-w-0 flex-1 max-md:flex max-md:items-center max-md:gap-2">
                            <div className="min-w-0 flex-1">
                                <p className="flex items-center gap-1.5 font-semibold">
                                    <PresenceDot presence={u.presence} />
                                    {u.name}
                                    {u.role === 'guest' && (
                                        <span className="rounded border px-1 text-[10px] text-muted-foreground">
                                            {t.common.roles.guest}
                                        </span>
                                    )}
                                </p>
                                <p className="truncate text-xs text-muted-foreground">{u.title}</p>
                            </div>
                            <div className="flex gap-1.5 max-md:-mr-3 md:mt-2">
                                {u.id !== s.me.id && (
                                    <Button size="xs" variant="outline" onClick={() => openDm(s.ws, u.id)}>
                                        <MessageCircle className="md:hidden" />
                                        <span className="max-md:sr-only">{t.common.message}</span>
                                    </Button>
                                )}
                                <Button size="xs" variant="ghost" onClick={() => openPanel(`profile:${u.id}`)}>
                                    {t.common.profile}
                                </Button>
                            </div>
                        </div>
                    </li>
                ))}
                {!list.length && (
                    <li className="col-span-full">
                        <EmptyState icon={Users} title={t.people.nobody}>
                            {t.people.nobodyToAdd(q)}
                        </EmptyState>
                    </li>
                )}
            </ul>
        </>
    );
}

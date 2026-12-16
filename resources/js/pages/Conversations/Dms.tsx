import { Link } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { Avatar, PageHeader } from '@/components/chat';
import { NewMessage } from '@/components/people-picker';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import { useWorkspace } from '@/lib/workspace';

export default function Dms() {
    const s = useWorkspace();
    const dms = s.convs.filter((c) => c.kind !== 'canal');
    return (
        <>
            <PageHeader title="Mensagens diretas">
                <NewMessage trigger={<Button size="sm" />}>
                    <Plus />
                    Nova
                </NewMessage>
            </PageHeader>
            <ul className="flex-1 overflow-y-auto">
                {dms.map((c) => {
                    const other = s.user(c.members.find((m) => m !== s.me.id) ?? '');
                    const unread = s.unread(c.id);
                    return (
                        <li key={c.id}>
                            <Link
                                href={`/w/${s.ws}/c/${c.id}`}
                                className="flex items-center gap-3 border-b px-4 py-3 hover:bg-accent/60"
                            >
                                <Avatar user={other} size={40} />
                                <span className="min-w-0 flex-1">
                                    <span className={cn('block', unread && 'font-bold')}>{c.name}</span>
                                    <span className="block truncate text-muted-foreground">
                                        {c.last ?? 'Sem mensagens'}
                                    </span>
                                </span>
                                {!!unread && (
                                    <span className="rounded-full bg-primary px-1.5 text-[11px] font-bold text-primary-foreground">
                                        {unread}
                                    </span>
                                )}
                            </Link>
                        </li>
                    );
                })}
            </ul>
        </>
    );
}

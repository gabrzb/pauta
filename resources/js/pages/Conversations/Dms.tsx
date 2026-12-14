import { Link } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { Avatar, PageHeader } from '@/components/chat';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import { useWorkspace } from '@/lib/workspace';

export default function Dms() {
    const s = useWorkspace();
    const dms = s.convs.filter((c) => c.kind !== 'canal');
    return (
        <>
            <PageHeader title="Mensagens diretas">
                <Button size="sm" render={<Link href={`/w/${s.ws}/pessoas`} />}>
                    <Plus />
                    Nova
                </Button>
            </PageHeader>
            <ul className="flex-1 overflow-y-auto">
                {dms.map((c) => {
                    const last = s.messages.filter((m) => m.convId === c.id).at(-1);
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
                                        {last
                                            ? `${last.userId === s.me.id ? 'Você: ' : ''}${last.text}`
                                            : 'Sem mensagens'}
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

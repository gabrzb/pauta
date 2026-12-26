import { useSyncExternalStore } from 'react';
import { X } from 'lucide-react';
import { Avatar } from '@/components/avatar';
import { plain } from '@/components/rich-text';
import { cn } from '@/lib/utils';
import { useWorkspace } from '@/lib/workspace';
import type { Message } from '@/types';
import { t } from '@/lang';

let replying: Message | null = null;
const replyListeners = new Set<() => void>();
export function setReplying(m: Message | null) {
    replying = m;
    replyListeners.forEach((l) => l());
    if (m) requestAnimationFrame(() => document.getElementById(`c-${m.convId}`)?.focus());
}
export const useReplying = () =>
    useSyncExternalStore(
        (l) => (replyListeners.add(l), () => replyListeners.delete(l)),
        () => replying,
    );

export function Quote({ q, onClose }: { q: NonNullable<Message['replyTo']>; onClose?: () => void }) {
    const s = useWorkspace();
    const who = s.user(q.userId);
    return (
        <fieldset
            className={cn(
                'relative mt-1 mb-2 max-w-xl min-w-0 border border-foreground/30 px-3.5 pt-1 pb-3 text-[0.9375rem] leading-normal hover:border-foreground/60',
                !onClose && 'w-fit min-w-[min(20rem,100%)]',
            )}
        >
            <legend className="-ml-1.5 flex max-w-full items-center gap-1.5 px-1.5 text-sm leading-5 font-semibold">
                <Avatar user={who} size={20} className="rounded-sm text-[8px]!" />
                <span className="truncate">{onClose ? t.chat.replyingTo(who.name) : who.name}</span>
            </legend>
            <div className="flex items-start gap-2">
                <button
                    className="min-w-0 flex-1 text-left outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-ring"
                    onClick={() =>
                        document.getElementById(`m-${q.id}`)?.scrollIntoView({ block: 'center', behavior: 'smooth' })
                    }
                >
                    <span className="line-clamp-3 text-muted-foreground">
                        {q.text ? plain(q.text) : t.chat.deletedMessage}
                    </span>
                </button>
                {onClose && (
                    <button
                        aria-label={t.chat.cancelReply}
                        onClick={onClose}
                        className="relative z-10 p-0.5 hover:bg-accent max-md:-my-2 max-md:-mr-1.5 max-md:p-3"
                    >
                        <X className="size-3.5" />
                    </button>
                )}
            </div>
        </fieldset>
    );
}

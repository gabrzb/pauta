import type { ComponentProps, ReactNode } from 'react';
import { Avatar } from '@/components/avatar';
import { Checkbox } from '@/components/ui/checkbox';
import type { User } from '@/types';

/** A person to tick in a list. */
export function PersonOption({
    user,
    sub,
    children,
    ...checkbox
}: ComponentProps<typeof Checkbox> & { user: User; sub?: ReactNode; children?: ReactNode }) {
    return (
        <li>
            <label className="flex cursor-pointer items-center gap-2.5 border-b px-3 py-2 last:border-0 hover:bg-accent/50 has-data-disabled:opacity-50">
                <Checkbox {...checkbox} />
                <Avatar user={user} size={26} />
                <span className="min-w-0 flex-1">
                    <span className="block truncate font-semibold">{user.name}</span>
                    {sub && <span className="block truncate text-xs text-muted-foreground">{sub}</span>}
                </span>
                {children}
            </label>
        </li>
    );
}

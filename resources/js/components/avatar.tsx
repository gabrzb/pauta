import { usePage } from '@inertiajs/react';
import { cn } from '@/lib/utils';
import type { User } from '@/types';

const AVATAR_COLORS = ['#9B6B4E', '#4E6580', '#6E5A88', '#5F6F5E', '#7A5A5E', '#7A6A4A', '#4F6B64', '#8A5A6E'];
const avatarColor = (id: string) => AVATAR_COLORS[(Number(id) || id.length) % AVATAR_COLORS.length];

export function Avatar({
    user,
    size = 36,
    className,
    ws: from,
}: {
    user: Pick<User, 'id' | 'initials' | 'avatar'> & Partial<User>;
    size?: number;
    className?: string;
    ws?: string;
}) {
    const open = usePage().url.match(/^\/w\/([^/?#]+)/)?.[1];
    const ws = from ?? open;
    if (user.avatar && ws)
        return (
            <img
                alt=""
                src={`/w/${ws}/people/${user.id}/avatar?v=${user.avatar}`}
                className={cn('shrink-0 rounded-md bg-accent object-cover', className)}
                style={{ width: size, height: size }}
            />
        );
    return (
        <span
            aria-hidden
            className={cn(
                'inline-flex shrink-0 items-center justify-center rounded-md font-bold text-white select-none',
                className,
            )}
            style={{ width: size, height: size, background: avatarColor(user.id), fontSize: size > 28 ? 13 : 10 }}
        >
            {user.initials}
        </span>
    );
}

export function PresenceDot({ presence, className }: { presence: User['presence']; className?: string }) {
    return (
        <span
            role="img"
            aria-label={presence}
            data-presence={presence}
            className={cn(
                'inline-block size-2 shrink-0 rounded-full',
                presence === 'online'
                    ? 'bg-success'
                    : presence === 'ausente'
                      ? 'border-[1.5px] border-success'
                      : 'border-[1.5px] border-muted-foreground',
                className,
            )}
        />
    );
}

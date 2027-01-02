import type { ComponentProps } from 'react';
import { cn } from '@/lib/utils';

export function UnreadBadge({ className, ...props }: ComponentProps<'span'>) {
    return (
        <span
            className={cn(
                'min-w-[18px] rounded-full bg-primary px-1.5 text-center text-[11px] leading-[18px] font-bold text-primary-foreground',
                className,
            )}
            {...props}
        />
    );
}

/** The badge over an icon: the parent must be `relative`. */
export function CornerBadge({ className, ...props }: ComponentProps<'span'>) {
    return (
        <UnreadBadge
            className={cn('absolute -top-1 -right-1.5 min-w-4 px-1 text-[10px] leading-4', className)}
            {...props}
        />
    );
}

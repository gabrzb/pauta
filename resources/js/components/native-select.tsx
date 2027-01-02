import type { ComponentProps } from 'react';
import { cn } from '@/lib/utils';

export function NativeSelect({
    empty,
    options,
    onChange,
    className,
    ...props
}: Omit<ComponentProps<'select'>, 'onChange'> & {
    empty?: string;
    options: { value: string | number; label: string }[];
    onChange: (value: string) => void;
}) {
    return (
        <select
            onChange={(e) => onChange(e.target.value)}
            className={cn(
                'h-8 max-w-full rounded-md border bg-background px-2 outline-none focus-visible:ring-2 focus-visible:ring-ring',
                className,
            )}
            {...props}
        >
            {empty !== undefined && <option value="">{empty}</option>}
            {options.map((o) => (
                <option key={o.value} value={o.value}>
                    {o.label}
                </option>
            ))}
        </select>
    );
}

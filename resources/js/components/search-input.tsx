import type { ComponentProps } from 'react';
import { Search } from 'lucide-react';
import { Input } from '@/components/ui/input';
import { cn } from '@/lib/utils';

export function SearchInput({
    label,
    placeholder = label,
    className,
    onChange,
    ...props
}: Omit<ComponentProps<typeof Input>, 'onChange'> & { label: string; onChange: (value: string) => void }) {
    return (
        <div className={cn('relative', className)}>
            <Search className="absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
            <Input
                aria-label={label}
                placeholder={placeholder}
                className="pl-8"
                onChange={(e) => onChange(e.target.value)}
                {...props}
            />
        </div>
    );
}

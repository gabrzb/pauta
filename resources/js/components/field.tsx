import { useRef, type ComponentProps, type ReactNode } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import { CircleAlert } from 'lucide-react';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { cn, fast } from '@/lib/utils';

export function FieldError({ id, error }: { id: string; error?: string }) {
    return (
        <AnimatePresence>
            {error && (
                <motion.p
                    id={id}
                    role="alert"
                    initial={{ opacity: 0, height: 0 }}
                    animate={{ opacity: 1, height: 'auto' }}
                    exit={{ opacity: 0, height: 0 }}
                    transition={fast}
                    className="flex items-center gap-1.5 text-xs text-destructive"
                >
                    <CircleAlert className="size-3.5 shrink-0" />
                    {error}
                </motion.p>
            )}
        </AnimatePresence>
    );
}

export function Field({
    id,
    label,
    error,
    aux,
    ...props
}: ComponentProps<typeof Input> & { id: string; label: string; error?: string; aux?: ReactNode }) {
    return (
        <div className="space-y-1.5">
            <div className="flex justify-between">
                <Label htmlFor={id}>{label}</Label>
                {aux}
            </div>
            <Input
                id={id}
                className="h-9.5"
                aria-invalid={!!error}
                aria-describedby={error ? `${id}-e` : undefined}
                {...props}
            />
            <FieldError id={`${id}-e`} error={error} />
        </div>
    );
}

export const emptyCode = (length: number) => Array<string>(length).fill('');

export function CodeInput({
    legend,
    label,
    value,
    clean,
    onChange,
    onComplete,
    error,
    children,
    ...props
}: {
    legend: string;
    label: (position: number) => string;
    value: string[];
    clean: (typed: string) => string;
    onChange: (value: string[]) => void;
    onComplete: (code: string) => void;
    error?: string;
    children?: ReactNode;
} & Pick<ComponentProps<'input'>, 'inputMode' | 'autoCapitalize'>) {
    const boxes = useRef<(HTMLInputElement | null)[]>([]);
    const set = (i: number, typed: string) => {
        const chars = clean(typed)
            .slice(0, value.length - i)
            .split('');
        const next = [...value];
        if (chars.length) next.splice(i, chars.length, ...chars);
        else next[i] = '';
        onChange(next);
        boxes.current[Math.min(i + chars.length, value.length - 1)]?.focus();
        if (next.every(Boolean)) onComplete(next.join(''));
    };
    return (
        <fieldset className="space-y-2">
            <legend className="sr-only">{legend}</legend>
            <div className="flex items-center gap-1.5">
                {children}
                {value.map((c, i) => (
                    <input
                        key={i}
                        ref={(el) => {
                            boxes.current[i] = el;
                        }}
                        aria-label={label(i + 1)}
                        aria-invalid={!!error}
                        value={c}
                        autoFocus={i === 0}
                        autoComplete={i === 0 ? 'one-time-code' : 'off'}
                        onChange={(e) => set(i, e.target.value)}
                        onKeyDown={(e) => e.key === 'Backspace' && !c && boxes.current[i - 1]?.focus()}
                        className={cn(
                            'h-12 w-full rounded-md border bg-card text-center font-mono text-xl uppercase outline-none focus:border-ring focus:ring-2 focus:ring-ring/30',
                            error && 'border-destructive',
                        )}
                        {...props}
                    />
                ))}
            </div>
            <FieldError id="code-e" error={error} />
        </fieldset>
    );
}

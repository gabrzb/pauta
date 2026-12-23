import { useState, type FormEvent, type KeyboardEvent, type ReactNode } from 'react';
import { Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';

export const reason = (err: unknown) => (err instanceof Error ? err.message : 'Algo deu errado. Tente de novo.');

/** On a phone Enter breaks the line, as its keyboard has no Shift+Enter. */
export const submitsOnEnter = (e: KeyboardEvent) =>
    e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing && !matchMedia('(pointer: coarse)').matches;

/** One action at a time, with its error in the person's words. */
export function useAction() {
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState<string>();
    const run = async (action: () => Promise<unknown>) => {
        setBusy(true);
        setError(undefined);
        try {
            await action();
        } catch (err) {
            setError(reason(err));
        } finally {
            setBusy(false);
        }
    };
    const submit = (action: () => Promise<unknown>) => (e: FormEvent) => {
        e.preventDefault();
        if (!busy) void run(action);
    };
    return { busy, error, run, submit };
}

export function Screen({ title, sub, children }: { title: string; sub?: ReactNode; children: ReactNode }) {
    return (
        <main className="flex min-h-dvh items-center justify-center p-6">
            <div className="w-full max-w-sm space-y-5">
                <div className="space-y-2">
                    <h1 className="text-2xl font-bold">{title}</h1>
                    {sub && <p className="leading-relaxed text-muted-foreground">{sub}</p>}
                </div>
                {children}
            </div>
        </main>
    );
}

export function Submit({ busy, children }: { busy: boolean; children: ReactNode }) {
    return (
        <Button type="submit" className="h-10 w-full" disabled={busy}>
            {busy && <Loader2 className="animate-spin" />}
            {children}
        </Button>
    );
}

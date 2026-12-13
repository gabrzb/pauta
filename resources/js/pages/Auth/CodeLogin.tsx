import { useRef, useState, type FormEvent } from 'react';
import { Link } from '@inertiajs/react';
import { ArrowLeft, CircleAlert } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';
import { cn } from '@/lib/utils';

export default function CodeLogin() {
    const [chars, setChars] = useState(['', '', '', '', '']);
    const [err, setErr] = useState('');
    const refs = useRef<(HTMLInputElement | null)[]>([]);
    const full = chars.every(Boolean);
    const set = (i: number, v: string) => {
        const clean = v
            .toUpperCase()
            .replace(/[^A-Z0-9]/g, '')
            .replace(/^AT/, '');
        const next = [...chars];
        clean
            .split('')
            .slice(0, 5 - i)
            .forEach((c, k) => (next[i + k] = c));
        if (!clean) next[i] = '';
        setChars(next);
        setErr('');
        refs.current[Math.min(i + Math.max(clean.length, 0), 4)]?.focus();
    };
    const submit = (e: FormEvent) => {
        e.preventDefault();
        if (!full) return setErr('O código tem 5 caracteres depois de AT-.');
        // shortcut: a validação do código e a prévia do workspace entram na Tarefa 11
    };
    return (
        <AuthLayout
            title="Entrar com código de acesso"
            sub="Digite o código que chegou por e-mail ou que o seu responsável entregou."
        >
            <form onSubmit={submit} className="space-y-4" noValidate>
                <fieldset className="space-y-2">
                    <legend className="sr-only">Código de acesso</legend>
                    <div className="flex items-center gap-1.5">
                        {['A', 'T'].map((c) => (
                            <span
                                key={c}
                                aria-hidden
                                className="flex h-12 w-full items-center justify-center rounded-md border bg-muted font-mono text-xl text-muted-foreground"
                            >
                                {c}
                            </span>
                        ))}
                        <span aria-hidden className="text-muted-foreground">
                            –
                        </span>
                        {chars.map((c, i) => (
                            <input
                                key={i}
                                ref={(el) => {
                                    refs.current[i] = el;
                                }}
                                aria-label={`Caractere ${i + 1} de 5`}
                                value={c}
                                autoFocus={i === 0}
                                autoCapitalize="characters"
                                autoComplete={i === 0 ? 'one-time-code' : 'off'}
                                onChange={(e) => set(i, e.target.value)}
                                onKeyDown={(e) => e.key === 'Backspace' && !c && refs.current[i - 1]?.focus()}
                                className={cn(
                                    'h-12 w-full rounded-md border bg-card text-center font-mono text-xl uppercase outline-none focus:border-ring focus:ring-2 focus:ring-ring/30',
                                    err && 'border-destructive',
                                )}
                            />
                        ))}
                    </div>
                    {err && (
                        <p role="alert" className="flex items-center gap-1.5 text-xs text-destructive">
                            <CircleAlert className="size-3.5" />
                            {err}
                        </p>
                    )}
                </fieldset>
                <Button type="submit" className="h-11 w-full text-base" disabled={!full}>
                    Entrar
                </Button>
            </form>
            <p className="text-muted-foreground">
                Sem código? Peça ao seu responsável ou ao RH. Cada código vale por 7 dias.
            </p>
            <Link href="/entrar" className="flex items-center gap-1 text-muted-foreground hover:text-foreground">
                <ArrowLeft className="size-4" />
                Entrar com e-mail e senha
            </Link>
        </AuthLayout>
    );
}

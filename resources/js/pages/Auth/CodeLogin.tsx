import { useEffect, useRef, useState, type FormEvent } from 'react';
import { Link, router, usePage } from '@inertiajs/react';
import { AnimatePresence, motion } from 'motion/react';
import { ArrowLeft, CircleAlert, Loader2 } from 'lucide-react';
import { fast } from '@/components/chat';
import { Button } from '@/components/ui/button';
import { days, usePlatform } from '@/lib/platform';
import { AuthLayout } from '@/layouts/auth-layout';
import { cn } from '@/lib/utils';

interface Preview {
    workspace: string;
    initials: string;
    group: string;
}

export default function CodeLogin() {
    const { codeDays } = usePlatform();
    const page = usePage();
    const [chars, setChars] = useState(['', '', '', '', '']);
    const [err, setErr] = useState('');
    const [preview, setPreview] = useState<Preview | null>(null);
    const [busy, setBusy] = useState(false);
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
        setPreview(null);
        refs.current[Math.min(i + Math.max(clean.length, 0), 4)]?.focus();
        if (next.every(Boolean)) router.post('/login/code/preview', { code: next.join('') }, { preserveState: true });
    };

    useEffect(() => setErr(page.props.errors.code ?? ''), [page.props.errors]);
    useEffect(() => {
        if (page.flash.preview) setPreview(page.flash.preview as Preview);
    }, [page.flash]);

    const submit = (e: FormEvent) => {
        e.preventDefault();
        if (!full) return setErr('O código tem 5 caracteres depois de AT-.');
        router.post(
            '/login/code',
            { code: chars.join('') },
            { onStart: () => setBusy(true), onFinish: () => setBusy(false) },
        );
    };
    return (
        <AuthLayout title="Entrar com código de acesso" sub="Digite o código que chegou no seu e-mail.">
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
                <AnimatePresence>
                    {preview && !err && (
                        <motion.div
                            initial={{ opacity: 0, height: 0 }}
                            animate={{ opacity: 1, height: 'auto' }}
                            exit={{ opacity: 0, height: 0 }}
                            transition={fast}
                            className="flex items-center gap-2.5 overflow-hidden rounded-lg bg-muted p-3"
                        >
                            <span className="flex size-9 items-center justify-center rounded-md bg-primary text-sm font-bold text-primary-foreground">
                                {preview.initials}
                            </span>
                            <span>
                                <strong className="block">{preview.workspace}</strong>
                                {preview.group && (
                                    <span className="text-xs text-muted-foreground">Grupo {preview.group}</span>
                                )}
                            </span>
                        </motion.div>
                    )}
                </AnimatePresence>
                <Button type="submit" className="h-11 w-full text-base" disabled={!full || busy}>
                    {busy && <Loader2 className="animate-spin" />}
                    Entrar
                </Button>
            </form>
            <p className="text-muted-foreground">
                Sem código? Peça ao seu responsável ou ao RH. Cada código vale por {days(codeDays)}.
            </p>
            <Link
                href="/login"
                className="flex items-center gap-1 text-muted-foreground hover:text-foreground max-md:min-h-10"
            >
                <ArrowLeft className="size-4" />
                Entrar com e-mail e senha
            </Link>
        </AuthLayout>
    );
}

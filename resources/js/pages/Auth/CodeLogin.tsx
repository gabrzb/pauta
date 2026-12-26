import { useEffect, useState, type FormEvent } from 'react';
import { Link, router, usePage } from '@inertiajs/react';
import { AnimatePresence, motion } from 'motion/react';
import { ArrowLeft, Loader2 } from 'lucide-react';
import { fast } from '@/lib/utils';
import { CodeInput, emptyCode } from '@/components/field';
import { Button } from '@/components/ui/button';
import { days, usePlatform } from '@/lib/platform';
import { AuthLayout } from '@/layouts/auth-layout';

const LENGTH = 8;

interface Preview {
    workspace: string;
    initials: string;
    group: string;
}

export default function CodeLogin() {
    const { codeDays } = usePlatform();
    const page = usePage();
    const [chars, setChars] = useState(emptyCode(LENGTH));
    const [err, setErr] = useState('');
    const [preview, setPreview] = useState<Preview | null>(null);
    const [busy, setBusy] = useState(false);
    const full = chars.every(Boolean);

    useEffect(() => setErr(page.props.errors.code ?? ''), [page.props.errors]);
    useEffect(() => {
        if (page.flash.preview) setPreview(page.flash.preview as Preview);
    }, [page.flash]);

    const submit = (e: FormEvent) => {
        e.preventDefault();
        if (!full) return setErr(`O código tem ${LENGTH} caracteres depois de AT-.`);
        router.post(
            '/login/code',
            { code: chars.join('') },
            { onStart: () => setBusy(true), onFinish: () => setBusy(false) },
        );
    };
    return (
        <AuthLayout title="Entrar com código de acesso" sub="Digite o código que chegou no seu e-mail.">
            <form onSubmit={submit} className="space-y-4" noValidate>
                <CodeInput
                    legend="Código de acesso"
                    label={(n) => `Caractere ${n} de ${LENGTH}`}
                    autoCapitalize="characters"
                    value={chars}
                    clean={(typed) =>
                        typed
                            .toUpperCase()
                            .replace(/[^A-Z0-9]/g, '')
                            .replace(/^AT(?=.{8})/, '')
                    }
                    onChange={(next) => {
                        setChars(next);
                        setErr('');
                        setPreview(null);
                    }}
                    onComplete={(code) => router.post('/login/code/preview', { code }, { preserveState: true })}
                    error={err}
                >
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
                </CodeInput>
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

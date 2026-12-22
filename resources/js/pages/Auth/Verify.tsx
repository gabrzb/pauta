import { useEffect, useRef, useState } from 'react';
import { Link, router, usePage } from '@inertiajs/react';
import { ArrowLeft, CircleAlert, KeyRound, MailCheck, Smartphone } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout, Field } from '@/layouts/auth-layout';
import { cn } from '@/lib/utils';

type Method = 'email' | 'authenticator' | 'key';

interface Props {
    email: string;
    purpose: 'email' | 'device';
    /** The code of the invite a sign-up came from, or empty. */
    invite: string;
    methods: Method[];
    /** The method the page opens on. */
    method: Method;
    /** Whether an e-mail code already went out for this login. */
    emailed: boolean;
}

const METHODS = {
    email: { title: 'Confira seu e-mail', choose: 'Receber código por e-mail', icon: MailCheck },
    authenticator: {
        title: 'Digite o código do aplicativo',
        choose: 'Usar o aplicativo autenticador',
        icon: Smartphone,
    },
    key: { title: 'Digite sua chave', choose: 'Usar a chave gerada', icon: KeyRound },
};

const EMPTY = ['', '', '', '', '', ''];

export default function Verify({ email, purpose, invite, methods, method: initial, emailed }: Props) {
    const page = usePage();
    const { errors } = page.props;
    const [code, setCode] = useState(EMPTY);
    const [method, setMethod] = useState(initial);
    const [key, setKey] = useState('');
    const [err, setErr] = useState('');
    const [sent, setSent] = useState(false);
    const refs = useRef<(HTMLInputElement | null)[]>([]);

    useEffect(() => setErr(errors.code ?? ''), [errors]);
    useEffect(() => {
        if (page.flash.resent === true) setSent(true);
    }, [page.flash]);
    // The server accepts one resend every 60 s.
    useEffect(() => {
        if (!sent) return;
        const t = setTimeout(() => setSent(false), 60_000);
        return () => clearTimeout(t);
    }, [sent]);

    const set = (i: number, v: string) => {
        const digits = v.replace(/\D/g, '');
        const next = [...code];
        digits
            .split('')
            .slice(0, 6 - i)
            .forEach((d, k) => (next[i + k] = d));
        if (!digits) next[i] = '';
        setCode(next);
        setErr('');
        refs.current[Math.min(i + Math.max(digits.length, 0), 5)]?.focus();
        if (next.every(Boolean)) router.post('/verify', { method, code: next.join('') });
    };
    const resend = () => router.post('/verify/resend', {}, { preserveScroll: true });
    const choose = (next: Method) => {
        setMethod(next);
        setCode(EMPTY);
        setKey('');
        setErr('');
        if (next === 'email' && !emailed) resend();
    };
    const Icon = METHODS[method].icon;

    return (
        <AuthLayout
            title={METHODS[method].title}
            sub={
                method === 'email' ? (
                    <>
                        Enviamos um código de 6 dígitos para <strong className="text-foreground">{email}</strong>. Ele
                        vale por 10 minutos.
                    </>
                ) : method === 'authenticator' ? (
                    'Abra o aplicativo autenticador no celular e digite os 6 dígitos que ele mostra para esta conta.'
                ) : (
                    'É a chave que você gerou em Segurança e guardou.'
                )
            }
        >
            <Icon className="size-8 text-muted-foreground" aria-hidden />
            {method === 'key' ? (
                <form
                    className="space-y-4"
                    noValidate
                    onSubmit={(e) => {
                        e.preventDefault();
                        router.post('/verify', { method, code: key });
                    }}
                >
                    <Field
                        id="key"
                        label="Chave"
                        autoFocus
                        autoComplete="off"
                        autoCapitalize="characters"
                        spellCheck={false}
                        value={key}
                        onChange={(e) => {
                            setKey(e.target.value);
                            setErr('');
                        }}
                        error={err}
                    />
                    <Button type="submit" size="lg" className="w-full" disabled={!key.trim()}>
                        Entrar
                    </Button>
                </form>
            ) : (
                <fieldset key={method} className="space-y-2">
                    <legend className="sr-only">Código de verificação</legend>
                    <div className="flex gap-2">
                        {code.map((c, i) => (
                            <input
                                key={i}
                                ref={(el) => {
                                    refs.current[i] = el;
                                }}
                                inputMode="numeric"
                                autoComplete={i === 0 ? 'one-time-code' : 'off'}
                                aria-label={`Dígito ${i + 1}`}
                                aria-invalid={!!err}
                                value={c}
                                autoFocus={i === 0}
                                onChange={(e) => set(i, e.target.value)}
                                onKeyDown={(e) => e.key === 'Backspace' && !c && refs.current[i - 1]?.focus()}
                                className={cn(
                                    'h-12 w-full rounded-md border bg-card text-center font-mono text-xl outline-none focus:border-ring focus:ring-2 focus:ring-ring/30',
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
            )}
            {method === 'email' && (
                <p className="text-muted-foreground">
                    Não chegou? Veja o spam ou{' '}
                    <button
                        type="button"
                        className="font-semibold text-primary hover:underline disabled:text-muted-foreground disabled:no-underline"
                        disabled={sent}
                        onClick={resend}
                    >
                        {sent ? 'reenviado, aguarde 60 s' : 'reenviar código'}
                    </button>
                    .
                </p>
            )}
            {methods.length > 1 && (
                <div className="flex flex-col gap-2">
                    {methods
                        .filter((m) => m !== method)
                        .map((m) => (
                            <Button key={m} type="button" variant="outline" size="lg" onClick={() => choose(m)}>
                                {METHODS[m].choose}
                            </Button>
                        ))}
                </div>
            )}
            <Link
                href={
                    purpose === 'email'
                        ? invite
                            ? `/signup?invite=${encodeURIComponent(invite)}`
                            : '/signup'
                        : '/login'
                }
                className="flex items-center gap-1 text-muted-foreground hover:text-foreground"
            >
                <ArrowLeft className="size-4" />
                Usar outro e-mail
            </Link>
        </AuthLayout>
    );
}

import { useEffect, useState } from 'react';
import { Link, router, usePage } from '@inertiajs/react';
import { ArrowLeft, KeyRound, LifeBuoy, MailCheck, Smartphone } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';
import { CodeInput, Field, emptyCode } from '@/components/field';
import { t } from '@/lang';

type Method = 'email' | 'authenticator' | 'key' | 'recovery';

interface Props {
    email: string;
    purpose: 'email' | 'device';
    invite: string;
    methods: Method[];
    method: Method;
    emailed: boolean;
}

const METHODS = {
    email: { title: t.auth.checkEmail, choose: t.auth.useEmail, icon: MailCheck },
    authenticator: {
        title: t.auth.enterAppCode,
        choose: t.auth.useApp,
        icon: Smartphone,
    },
    key: { title: t.auth.enterKey, choose: t.auth.useKey, icon: KeyRound },
    recovery: { title: t.auth.enterRecovery, choose: t.auth.useRecovery, icon: LifeBuoy },
};

export default function Verify({ email, purpose, invite, methods, method: initial, emailed }: Props) {
    const page = usePage();
    const { errors } = page.props;
    const [code, setCode] = useState(emptyCode(6));
    const [method, setMethod] = useState(initial);
    const [key, setKey] = useState('');
    const [err, setErr] = useState('');
    const [sent, setSent] = useState(false);

    useEffect(() => setErr(errors.code ?? ''), [errors]);
    useEffect(() => {
        if (page.flash.resent === true) setSent(true);
    }, [page.flash]);
    useEffect(() => {
        if (!sent) return;
        const t = setTimeout(() => setSent(false), 60_000);
        return () => clearTimeout(t);
    }, [sent]);

    const resend = () => router.post('/verify/resend', {}, { preserveScroll: true });
    const choose = (next: Method) => {
        setMethod(next);
        setCode(emptyCode(6));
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
                        {t.auth.codeSentBefore} <strong className="text-foreground">{email}</strong>
                        {t.auth.codeSentAfter}
                    </>
                ) : method === 'authenticator' ? (
                    t.auth.appHelp
                ) : method === 'recovery' ? (
                    t.auth.recoveryHelp
                ) : (
                    t.auth.keyHelp
                )
            }
        >
            <Icon className="size-8 text-muted-foreground" aria-hidden />
            {method === 'key' || method === 'recovery' ? (
                <form
                    key={method}
                    className="space-y-4"
                    noValidate
                    onSubmit={(e) => {
                        e.preventDefault();
                        router.post('/verify', { method, code: key });
                    }}
                >
                    <Field
                        id="key"
                        label={method === 'key' ? t.common.key : t.auth.recoveryCode}
                        autoFocus
                        autoComplete="off"
                        autoCapitalize={method === 'key' ? 'characters' : 'none'}
                        spellCheck={false}
                        value={key}
                        onChange={(e) => {
                            setKey(e.target.value);
                            setErr('');
                        }}
                        error={err}
                    />
                    <Button type="submit" size="lg" className="w-full" disabled={!key.trim()}>
                        {t.common.logIn}
                    </Button>
                </form>
            ) : (
                <CodeInput
                    key={method}
                    legend={t.auth.verificationCode}
                    label={(n) => t.auth.digit(n)}
                    inputMode="numeric"
                    value={code}
                    clean={(typed) => typed.replace(/\D/g, '')}
                    onChange={(next) => {
                        setCode(next);
                        setErr('');
                    }}
                    onComplete={(typed) => router.post('/verify', { method, code: typed })}
                    error={err}
                />
            )}
            {method === 'email' && (
                <p className="text-muted-foreground">
                    {t.auth.didntArrive}{' '}
                    <button
                        type="button"
                        className="font-semibold text-primary hover:underline disabled:text-muted-foreground disabled:no-underline"
                        disabled={sent}
                        onClick={resend}
                    >
                        {sent ? t.auth.resent : t.auth.resend}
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
                className="flex items-center gap-1 text-muted-foreground hover:text-foreground max-md:min-h-10"
            >
                <ArrowLeft className="size-4" />
                {t.auth.otherEmail}
            </Link>
        </AuthLayout>
    );
}

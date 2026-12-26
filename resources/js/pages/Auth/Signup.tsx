import { useState, type FormEvent } from 'react';
import { Link, useForm, usePage } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';
import { cn } from '@/lib/utils';
import { Field } from '@/components/field';
import { emailOk } from '@/lib/utils';
import { t } from '@/lang';

interface SignupProps {
    invite: { code: string; workspace: string; inviter: string; email: string } | null;
    [key: string]: unknown;
}

export default function Signup() {
    const { invite } = usePage<SignupProps>().props;
    const form = useForm({ name: '', email: invite?.email ?? '', password: '', invite: invite?.code ?? '' });
    const f = form.data;
    const [local, setErr] = useState<Record<string, string>>({});
    const err = {
        name: local.name ?? form.errors.name,
        email: local.email ?? form.errors.email,
        password: local.password ?? form.errors.password,
    };
    const strength = [
        f.password.length >= 8,
        /\d/.test(f.password),
        /[A-Z]/.test(f.password),
        /[^\w]/.test(f.password),
    ].filter(Boolean).length;
    const submit = (e: FormEvent) => {
        e.preventDefault();
        const errors: Record<string, string> = {};
        if (f.name.trim().split(' ').length < 2) errors.name = t.auth.nameShort;
        if (!emailOk(f.email)) errors.email = t.auth.emailInvalid;
        if (f.password.length < 8) errors.password = t.auth.passwordShort;
        setErr(errors);
        if (!Object.keys(errors).length) form.post('/signup');
    };
    return (
        <AuthLayout
            title={invite ? t.auth.signUpFor(invite.workspace) : t.auth.signUpTitle}
            sub={invite ? t.auth.invitedSub(invite.inviter) : t.auth.signUpSub}
        >
            <form onSubmit={submit} className="space-y-4" noValidate>
                <Field
                    id="name"
                    label={t.common.fullName}
                    autoComplete="name"
                    autoFocus
                    value={f.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    error={err.name}
                />
                <Field
                    id="email"
                    label={t.auth.workEmail}
                    type="email"
                    autoComplete="email"
                    value={f.email}
                    onChange={(e) => form.setData('email', e.target.value)}
                    error={err.email}
                />
                <Field
                    id="password"
                    label={t.common.password}
                    type="password"
                    autoComplete="new-password"
                    value={f.password}
                    onChange={(e) => form.setData('password', e.target.value)}
                    error={err.password}
                />
                {f.password && (
                    <div aria-live="polite" className="space-y-1">
                        <div className="flex gap-1">
                            {[0, 1, 2, 3].map((i) => (
                                <span
                                    key={i}
                                    className={cn(
                                        'h-1 flex-1 rounded',
                                        i < strength
                                            ? strength > 2
                                                ? 'bg-success'
                                                : 'bg-muted-foreground'
                                            : 'bg-border',
                                    )}
                                />
                            ))}
                        </div>
                        <p className="text-xs text-muted-foreground">
                            {
                                [
                                    t.auth.strength0,
                                    t.auth.strength1,
                                    t.auth.strength2,
                                    t.auth.strength3,
                                    t.auth.strength4,
                                ][strength]
                            }
                        </p>
                    </div>
                )}
                <Button type="submit" className="h-10 w-full" disabled={form.processing}>
                    {form.processing && <Loader2 className="animate-spin" />}
                    {t.common.createAccount}
                </Button>
                <p className="text-xs text-muted-foreground">{t.auth.terms}</p>
            </form>
            <p className="text-muted-foreground">
                {t.auth.haveAccount}{' '}
                <Link href="/login" className="font-semibold text-primary hover:underline">
                    {t.common.logIn}
                </Link>
            </p>
        </AuthLayout>
    );
}

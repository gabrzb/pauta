import { useState } from 'react';
import { Link, useForm, usePage } from '@inertiajs/react';
import { ArrowLeft, Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';
import { Field } from '@/components/field';
import { emailOk } from '@/lib/utils';
import { t } from '@/lang';

export default function Forgot() {
    const form = useForm({ email: '' });
    const [err, setErr] = useState('');
    const { sent } = usePage().flash;
    if (typeof sent === 'string')
        return (
            <AuthLayout
                title={t.auth.linkSent}
                sub={
                    <>
                        {t.auth.linkSentBefore} <strong className="text-foreground">{sent}</strong>{' '}
                        {t.auth.linkSentAfter}
                    </>
                }
            >
                <Link
                    href="/login"
                    className="flex items-center gap-1 text-muted-foreground hover:text-foreground max-md:min-h-10"
                >
                    <ArrowLeft className="size-4" />
                    {t.auth.backToLogin}
                </Link>
            </AuthLayout>
        );
    return (
        <AuthLayout title={t.auth.recover} sub={t.auth.recoverSub}>
            <form
                className="space-y-4"
                noValidate
                onSubmit={(e) => {
                    e.preventDefault();
                    if (!emailOk(form.data.email)) return setErr(t.auth.emailInvalid);
                    form.post('/forgot-password');
                }}
            >
                <Field
                    id="email"
                    label={t.common.email}
                    type="email"
                    autoFocus
                    autoComplete="email"
                    value={form.data.email}
                    onChange={(e) => (form.setData('email', e.target.value), setErr(''))}
                    error={err || form.errors.email}
                />
                <Button type="submit" className="h-10 w-full" disabled={form.processing}>
                    {form.processing && <Loader2 className="animate-spin" />}
                    {t.auth.sendLink}
                </Button>
            </form>
            <Link
                href="/login"
                className="flex items-center gap-1 text-muted-foreground hover:text-foreground max-md:min-h-10"
            >
                <ArrowLeft className="size-4" />
                {t.auth.backToLogin}
            </Link>
        </AuthLayout>
    );
}

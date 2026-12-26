import type { FormEvent, ReactNode } from 'react';
import { Link, router, useForm, usePage } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import { LogoPicker } from '@/components/logo-picker';
import { MailFromField, MailServerFields, STARTTLS, useMailForm } from '@/components/mail-form';
import { Copyable } from '@/components/security';
import { Button } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';
import { usePlatform } from '@/lib/platform';
import { Field } from '@/components/field';
import { t } from '@/lang';

interface Settings {
    name: string;
    invite_only: boolean;
    max_file_mb: number;
    invite_days: number;
    code_days: number;
    storage_gb: number | null;
}

interface Props {
    step: 'account' | 'mail' | 'confirm' | 'key' | 'ready' | 'appearance' | 'workspace';
    email: string;
    settings: Settings;
}

const finish = () => router.put('/setup');

export default function Setup({ step, email, settings }: Props) {
    switch (step) {
        case 'account':
            return <Account />;
        case 'mail':
            return <MailServer email={email} />;
        case 'confirm':
            return <ConfirmEmail email={email} />;
        case 'appearance':
            return <Appearance settings={settings} />;
        case 'workspace':
            return <Workspace email={email} />;
        default:
            return <LoginKey issued={step === 'ready'} />;
    }
}

function Step({
    number,
    title,
    sub,
    children,
}: {
    number: number;
    title: string;
    sub: ReactNode;
    children: ReactNode;
}) {
    return (
        <AuthLayout key={title} title={title} sub={sub}>
            {children}
            <p className="text-xs text-muted-foreground">{t.setup.step(number)}</p>
        </AuthLayout>
    );
}

function Submit({ processing, children }: { processing: boolean; children: ReactNode }) {
    return (
        <Button type="submit" className="h-10 w-full" disabled={processing}>
            {processing && <Loader2 className="animate-spin" />}
            {children}
        </Button>
    );
}

const submit = (send: () => void) => (e: FormEvent) => {
    e.preventDefault();
    send();
};

function Account() {
    const form = useForm({ name: '', email: '', password: '' });
    const field = (key: keyof typeof form.data) => ({
        id: key,
        value: form.data[key],
        onChange: (e: React.ChangeEvent<HTMLInputElement>) => form.setData(key, e.target.value),
        error: form.errors[key],
    });

    return (
        <Step number={1} title={t.setup.accountTitle} sub={t.setup.accountSub}>
            <form className="space-y-4" noValidate onSubmit={submit(() => form.post('/setup'))}>
                <Field label={t.common.fullName} autoComplete="name" autoFocus {...field('name')} />
                <Field label={t.common.email} type="email" autoComplete="email" {...field('email')} />
                <Field label={t.common.password} type="password" autoComplete="new-password" {...field('password')} />
                <Submit processing={form.processing}>{t.common.createAccount}</Submit>
            </form>
        </Step>
    );
}

function MailServer({ email }: { email: string }) {
    const form = useMailForm();

    return (
        <Step number={2} title={t.setup.mailTitle} sub={t.setup.mailSub(STARTTLS)}>
            <form
                className="space-y-4"
                noValidate
                autoComplete="off"
                onSubmit={submit(() =>
                    form.put('/superadmin/mail', {
                        // Coming from ?step=server, the answer is this same step.
                        onSuccess: (page) => {
                            if (page.url !== '/setup') router.visit('/setup');
                        },
                    }),
                )}
            >
                <MailServerFields form={form} />
                <MailFromField form={form} />
                <Submit processing={form.processing}>{form.processing ? t.setup.testing : t.setup.testAndSave}</Submit>
                <p className="text-xs text-muted-foreground">{t.setup.testGoesTo(email)}</p>
            </form>
        </Step>
    );
}

function ConfirmEmail({ email }: { email: string }) {
    const address = useForm({ email });
    const code = useForm({ code: '' });

    return (
        <Step number={2} title={t.setup.confirmTitle} sub={t.setup.confirmSub}>
            <form
                className="space-y-4"
                noValidate
                onSubmit={submit(() => address.post('/setup/code', { preserveState: true }))}
            >
                <Field
                    id="email"
                    label={t.setup.yourEmail}
                    type="email"
                    autoComplete="email"
                    value={address.data.email}
                    onChange={(e) => address.setData('email', e.target.value)}
                    error={address.errors.email}
                />
                <Button type="submit" variant="outline" className="h-10 w-full" disabled={address.processing}>
                    {t.setup.sendCode}
                </Button>
            </form>
            <form
                className="space-y-4 border-t pt-5"
                noValidate
                onSubmit={submit(() => code.put('/setup/code', { preserveState: 'errors' }))}
            >
                <Field
                    id="code"
                    label={t.common.sixDigitCode}
                    inputMode="numeric"
                    autoComplete="one-time-code"
                    maxLength={6}
                    value={code.data.code}
                    onChange={(e) => code.setData('code', e.target.value.replace(/\D/g, ''))}
                    error={code.errors.code}
                />
                <Submit processing={code.processing}>{t.common.confirm}</Submit>
            </form>
            <p className="text-muted-foreground">
                {t.setup.didntArrive}{' '}
                <Link href="/setup?step=server" className="font-semibold text-primary hover:underline">
                    {t.setup.changeMail}
                </Link>
                .
            </p>
        </Step>
    );
}

function LoginKey({ issued }: { issued: boolean }) {
    const { key } = usePage().flash;
    const generate = () => router.post('/setup/key');
    const next = (label: string) => (
        <Button className="h-10 w-full" onClick={() => router.visit('/setup?step=appearance')}>
            {label}
        </Button>
    );

    if (typeof key === 'string')
        return (
            <Step number={3} title={t.common.keepKey} sub={t.setup.keepKeySub}>
                <Copyable id="generated-key" label={t.common.key} value={key} />
                {next(t.common.keyKept)}
            </Step>
        );

    return (
        <Step number={3} title={t.setup.keyTitle} sub={t.setup.keySub}>
            {issued ? (
                <>
                    <p>{t.setup.keyAgain}</p>
                    <Button variant="outline" className="h-10 w-full" onClick={generate}>
                        {t.setup.createAnotherKey}
                    </Button>
                    {next(t.common.keyKept)}
                </>
            ) : (
                <Button className="h-10 w-full" onClick={generate}>
                    {t.setup.createKey}
                </Button>
            )}
        </Step>
    );
}

function Appearance({ settings }: { settings: Settings }) {
    const form = useForm({ ...settings });

    return (
        <Step number={4} title={t.setup.brandTitle} sub={t.setup.brandSub}>
            <form
                className="space-y-5"
                noValidate
                onSubmit={submit(() =>
                    form.put('/superadmin/settings', { onSuccess: () => router.visit('/setup?step=workspace') }),
                )}
            >
                <Field
                    id="name"
                    label={t.common.platformName}
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    error={form.errors.name}
                />
                <LogoPicker />
                <Submit processing={form.processing}>{t.common.continue}</Submit>
            </form>
        </Step>
    );
}

function Workspace({ email }: { email: string }) {
    const { inviteDays } = usePlatform();
    const form = useForm({ name: '', admin_email: '' });

    return (
        <Step number={5} title={t.setup.workspaceTitle} sub={t.setup.workspaceSub(t.common.days(inviteDays), email)}>
            <form
                className="space-y-4"
                noValidate
                onSubmit={submit(() => form.post('/superadmin/workspaces', { onSuccess: finish }))}
            >
                <Field
                    id="ws-name"
                    label={t.common.workspaceName}
                    autoFocus
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    error={form.errors.name}
                />
                <Field
                    id="ws-admin"
                    label={t.common.adminEmail}
                    type="email"
                    value={form.data.admin_email}
                    onChange={(e) => form.setData('admin_email', e.target.value)}
                    error={form.errors.admin_email}
                />
                <Submit processing={form.processing}>{t.setup.createAndFinish}</Submit>
            </form>
            <Button variant="ghost" className="h-10 w-full" onClick={finish}>
                {t.setup.finish}
            </Button>
        </Step>
    );
}

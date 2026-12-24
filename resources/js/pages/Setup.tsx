import type { FormEvent, ReactNode } from 'react';
import { Link, router, useForm, usePage } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import { LogoPicker } from '@/components/logo-picker';
import { MailFromField, MailServerFields, STARTTLS, useMailForm } from '@/components/mail-form';
import { Copyable } from '@/components/security';
import { Button } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';
import { days, usePlatform } from '@/lib/platform';
import { Field } from '@/components/field';

interface Settings {
    name: string;
    invite_only: boolean;
    max_file_mb: number;
    invite_days: number;
    code_days: number;
    storage_gb: number | null;
}

interface Props {
    step: 'account' | 'mail' | 'confirm' | 'key' | 'ready' | 'aparencia' | 'workspace';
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
        case 'aparencia':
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
            <p className="text-xs text-muted-foreground">Passo {number} de 5</p>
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
        <Step
            number={1}
            title="Crie a conta de superadmin"
            sub="Ela cria os workspaces e cuida da plataforma, mas não participa das conversas. Para conversar, você vai usar outra conta, com outro e-mail."
        >
            <form className="space-y-4" noValidate onSubmit={submit(() => form.post('/setup'))}>
                <Field label="Nome completo" autoComplete="name" autoFocus {...field('name')} />
                <Field label="E-mail" type="email" autoComplete="email" {...field('email')} />
                <Field label="Senha" type="password" autoComplete="new-password" {...field('password')} />
                <Submit processing={form.processing}>Criar conta</Submit>
            </form>
        </Step>
    );
}

function MailServer({ email }: { email: string }) {
    const form = useMailForm();

    return (
        <Step
            number={2}
            title="Configure o envio de e-mails"
            sub={`Convites e códigos de acesso saem por aqui. ${STARTTLS}`}
        >
            <form
                className="space-y-4"
                noValidate
                autoComplete="off"
                onSubmit={submit(() =>
                    form.put('/superadmin/mail', {
                        // Coming from ?etapa=servidor, the answer is this same step.
                        onSuccess: (page) => {
                            if (page.url !== '/setup') router.visit('/setup');
                        },
                    }),
                )}
            >
                <MailServerFields form={form} />
                <MailFromField form={form} />
                <Submit processing={form.processing}>{form.processing ? 'Testando' : 'Testar e salvar'}</Submit>
                <p className="text-xs text-muted-foreground">
                    Um e-mail de teste vai para {email}. Se o envio falhar, nada é salvo.
                </p>
            </form>
        </Step>
    );
}

function ConfirmEmail({ email }: { email: string }) {
    const address = useForm({ email });
    const code = useForm({ code: '' });

    return (
        <Step
            number={2}
            title="Confirme seu e-mail"
            sub="Toda vez que você entrar, um código vai para este endereço. Se ele estiver errado, corrija agora."
        >
            <form
                className="space-y-4"
                noValidate
                onSubmit={submit(() => address.post('/setup/code', { preserveState: true }))}
            >
                <Field
                    id="email"
                    label="Seu e-mail"
                    type="email"
                    autoComplete="email"
                    value={address.data.email}
                    onChange={(e) => address.setData('email', e.target.value)}
                    error={address.errors.email}
                />
                <Button type="submit" variant="outline" className="h-10 w-full" disabled={address.processing}>
                    Enviar código
                </Button>
            </form>
            <form
                className="space-y-4 border-t pt-5"
                noValidate
                onSubmit={submit(() => code.put('/setup/code', { preserveState: 'errors' }))}
            >
                <Field
                    id="code"
                    label="Código de 6 dígitos"
                    inputMode="numeric"
                    autoComplete="one-time-code"
                    maxLength={6}
                    value={code.data.code}
                    onChange={(e) => code.setData('code', e.target.value.replace(/\D/g, ''))}
                    error={code.errors.code}
                />
                <Submit processing={code.processing}>Confirmar</Submit>
            </form>
            <p className="text-muted-foreground">
                Não chegou? Veja o spam ou{' '}
                <Link href="/setup?etapa=servidor" className="font-semibold text-primary hover:underline">
                    troque o servidor de e-mail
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
        <Button className="h-10 w-full" onClick={() => router.visit('/setup?etapa=aparencia')}>
            {label}
        </Button>
    );

    if (typeof key === 'string')
        return (
            <Step
                number={3}
                title="Guarde sua chave"
                sub="Ela só aparece agora. Guarde num gerenciador de senhas ou anote num lugar seguro."
            >
                <Copyable id="generated-key" label="Chave" value={key} />
                {next('Já guardei a chave')}
            </Step>
        );

    return (
        <Step
            number={3}
            title="Gere uma chave de acesso"
            sub="Se o e-mail parar de funcionar, o código para entrar não chega. Com a chave, você entra mesmo assim."
        >
            {issued ? (
                <>
                    <p>Você já gerou uma chave. Se não a guardou, gere outra: a anterior para de funcionar.</p>
                    <Button variant="outline" className="h-10 w-full" onClick={generate}>
                        Gerar outra chave
                    </Button>
                    {next('Já guardei a chave')}
                </>
            ) : (
                <Button className="h-10 w-full" onClick={generate}>
                    Gerar chave
                </Button>
            )}
        </Step>
    );
}

function Appearance({ settings }: { settings: Settings }) {
    const form = useForm({ ...settings });

    return (
        <Step
            number={4}
            title="Nome e logo"
            sub="Aparecem no login, na aba do navegador e nos e-mails. Dá para mudar depois."
        >
            <form
                className="space-y-5"
                noValidate
                onSubmit={submit(() =>
                    form.put('/superadmin/settings', { onSuccess: () => router.visit('/setup?etapa=workspace') }),
                )}
            >
                <Field
                    id="name"
                    label="Nome da plataforma"
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    error={form.errors.name}
                />
                <LogoPicker />
                <Submit processing={form.processing}>Continuar</Submit>
            </form>
        </Step>
    );
}

function Workspace({ email }: { email: string }) {
    const { inviteDays } = usePlatform();
    const form = useForm({ name: '', admin_email: '' });

    return (
        <Step
            number={5}
            title="Crie o primeiro workspace"
            sub={`Quem administra recebe um convite por e-mail, válido por ${days(inviteDays)}. Se for você, use um endereço diferente de ${email}.`}
        >
            <form
                className="space-y-4"
                noValidate
                onSubmit={submit(() => form.post('/superadmin/workspaces', { onSuccess: finish }))}
            >
                <Field
                    id="ws-name"
                    label="Nome do workspace"
                    autoFocus
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                    error={form.errors.name}
                />
                <Field
                    id="ws-admin"
                    label="E-mail do administrador"
                    type="email"
                    value={form.data.admin_email}
                    onChange={(e) => form.setData('admin_email', e.target.value)}
                    error={form.errors.admin_email}
                />
                <Submit processing={form.processing}>Criar e concluir</Submit>
            </form>
            <Button variant="ghost" className="h-10 w-full" onClick={finish}>
                Concluir sem workspace
            </Button>
        </Step>
    );
}

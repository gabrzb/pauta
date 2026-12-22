import { useForm } from '@inertiajs/react';
import { Field } from '@/layouts/auth-layout';

export const STARTTLS = 'A conexão usa STARTTLS, normalmente na porta 587. A porta 465 não funciona.';

export function useMailForm(
    mail: { host?: string | null; port?: number; username?: string | null; from?: string | null } = {},
) {
    return useForm({
        host: mail.host ?? '',
        port: String(mail.port ?? 587),
        username: mail.username ?? '',
        password: '',
        from: mail.from ?? '',
    });
}

type MailForm = ReturnType<typeof useMailForm>;

const field = (form: MailForm, key: keyof MailForm['data']) => ({
    id: key,
    value: form.data[key],
    onChange: (e: React.ChangeEvent<HTMLInputElement>) => form.setData(key, e.target.value),
    error: form.errors[key],
});

export function MailServerFields({ form, hasPassword }: { form: MailForm; hasPassword?: boolean }) {
    return (
        <>
            <div className="grid gap-4 sm:grid-cols-[1fr_6rem]">
                <Field label="Servidor" placeholder="smtp.exemplo.com.br" {...field(form, 'host')} />
                <Field label="Porta" inputMode="numeric" {...field(form, 'port')} />
            </div>
            <Field label="Usuário" autoComplete="off" {...field(form, 'username')} />
            <Field
                label="Senha"
                type="password"
                autoComplete="new-password"
                placeholder={hasPassword ? 'Senha definida. Preencha só para trocar.' : undefined}
                {...field(form, 'password')}
            />
        </>
    );
}

export function MailFromField({ form }: { form: MailForm }) {
    return (
        <Field
            label="E-mail do remetente"
            type="email"
            placeholder="nao-responda@exemplo.com.br"
            {...field(form, 'from')}
        />
    );
}

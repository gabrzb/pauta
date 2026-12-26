import { useForm } from '@inertiajs/react';
import { Field } from '@/components/field';
import { t } from '@/lang';

export const STARTTLS = t.setup.starttls;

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
                <Field label={t.setup.server} placeholder={t.setup.serverExample} {...field(form, 'host')} />
                <Field label={t.setup.port} inputMode="numeric" {...field(form, 'port')} />
            </div>
            <Field label={t.setup.user} autoComplete="off" {...field(form, 'username')} />
            <Field
                label={t.common.password}
                type="password"
                autoComplete="new-password"
                placeholder={hasPassword ? t.setup.passwordSet : undefined}
                {...field(form, 'password')}
            />
        </>
    );
}

export function MailFromField({ form }: { form: MailForm }) {
    return <Field label={t.setup.from} type="email" placeholder={t.setup.fromExample} {...field(form, 'from')} />;
}

import { router, useForm } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Field } from '@/layouts/auth-layout';
import { Section } from '@/layouts/superadmin-layout';

interface Props {
    mail: {
        /** Null while e-mails go out through the server in .env. */
        host: string | null;
        port: number;
        username: string | null;
        from: string | null;
        has_password: boolean;
    };
}

export default function Mail({ mail }: Props) {
    const form = useForm({
        host: mail.host ?? '',
        port: String(mail.port),
        username: mail.username ?? '',
        password: '',
        from: mail.from ?? '',
    });
    const field = (key: keyof typeof form.data) => ({
        id: key,
        value: form.data[key],
        onChange: (e: React.ChangeEvent<HTMLInputElement>) => form.setData(key, e.target.value),
        error: form.errors[key],
    });

    return (
        <form
            className="p-4 md:p-8"
            noValidate
            autoComplete="off"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/superadmin/mail', { preserveScroll: true, onSuccess: () => form.reset('password') });
            }}
        >
            <div className="space-y-1 pb-5">
                <h1 className="text-xl font-bold md:text-[22px]">E-mail</h1>
                <p className="text-muted-foreground">
                    {mail.host
                        ? `Os e-mails saem por ${mail.host}.`
                        : 'Os e-mails saem pelo servidor configurado na instalação.'}
                </p>
            </div>
            <Section
                title="Servidor SMTP"
                desc="A conexão usa STARTTLS, normalmente na porta 587. A porta 465 não funciona."
            >
                <div className="grid gap-4 sm:grid-cols-[1fr_6rem]">
                    <Field label="Servidor" placeholder="smtp.exemplo.com.br" {...field('host')} />
                    <Field label="Porta" inputMode="numeric" {...field('port')} />
                </div>
                <Field label="Usuário" autoComplete="off" {...field('username')} />
                <Field
                    label="Senha"
                    type="password"
                    autoComplete="new-password"
                    placeholder={mail.has_password ? 'Senha definida. Preencha só para trocar.' : undefined}
                    {...field('password')}
                />
            </Section>
            <Section title="Remetente" desc="O endereço precisa ser aceito pelo servidor acima.">
                <Field
                    label="E-mail do remetente"
                    type="email"
                    placeholder="nao-responda@exemplo.com.br"
                    {...field('from')}
                />
            </Section>
            <div className="flex flex-wrap items-center gap-4 border-t pt-5">
                <Button type="submit" disabled={form.processing}>
                    {form.processing && <Loader2 className="animate-spin" />}
                    {form.processing ? 'Testando' : 'Testar e salvar'}
                </Button>
                {mail.host && (
                    <Button
                        type="button"
                        variant="outline"
                        disabled={form.processing}
                        onClick={() =>
                            router.delete('/superadmin/mail', { preserveScroll: true, preserveState: false })
                        }
                    >
                        Voltar ao servidor da instalação
                    </Button>
                )}
                <p className="text-xs text-muted-foreground">
                    Você recebe um e-mail de teste. Se o envio falhar, nada muda.
                </p>
            </div>
        </form>
    );
}

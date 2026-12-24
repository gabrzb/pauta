import { useState } from 'react';
import { Link, useForm, usePage } from '@inertiajs/react';
import { ArrowLeft, Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { AuthLayout } from '@/layouts/auth-layout';
import { Field } from '@/components/field';
import { emailOk } from '@/lib/utils';

export default function Forgot() {
    const form = useForm({ email: '' });
    const [err, setErr] = useState('');
    const { sent } = usePage().flash;
    if (typeof sent === 'string')
        return (
            <AuthLayout
                title="Link enviado"
                sub={
                    <>
                        Se <strong className="text-foreground">{sent}</strong> tiver conta, chega um link em até 2
                        minutos. Ele vale por 1 hora.
                    </>
                }
            >
                <Link
                    href="/login"
                    className="flex items-center gap-1 text-muted-foreground hover:text-foreground max-md:min-h-10"
                >
                    <ArrowLeft className="size-4" />
                    Voltar para o login
                </Link>
            </AuthLayout>
        );
    return (
        <AuthLayout
            title="Recuperar senha"
            sub="Informe o e-mail da conta e enviamos um link para criar uma senha nova."
        >
            <form
                className="space-y-4"
                noValidate
                onSubmit={(e) => {
                    e.preventDefault();
                    if (!emailOk(form.data.email)) return setErr('Digite um e-mail válido.');
                    form.post('/forgot-password');
                }}
            >
                <Field
                    id="email"
                    label="E-mail"
                    type="email"
                    autoFocus
                    autoComplete="email"
                    value={form.data.email}
                    onChange={(e) => (form.setData('email', e.target.value), setErr(''))}
                    error={err || form.errors.email}
                />
                <Button type="submit" className="h-10 w-full" disabled={form.processing}>
                    {form.processing && <Loader2 className="animate-spin" />}
                    Enviar link
                </Button>
            </form>
            <Link
                href="/login"
                className="flex items-center gap-1 text-muted-foreground hover:text-foreground max-md:min-h-10"
            >
                <ArrowLeft className="size-4" />
                Voltar para o login
            </Link>
        </AuthLayout>
    );
}
